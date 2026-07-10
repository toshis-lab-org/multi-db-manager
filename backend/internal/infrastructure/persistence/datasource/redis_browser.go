package datasource

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	"github.com/redis/go-redis/v9"
)

const redisValuePreviewLimit = 200

type RedisBrowser struct{}

func NewRedisBrowser() *RedisBrowser {
	return &RedisBrowser{}
}

func (b *RedisBrowser) SearchKeys(
	ctx context.Context,
	dataSource domain.DataSource,
	request domain.RedisKeySearchRequest,
) (domain.RedisKeySearchResult, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(request.TimeoutMS)*time.Millisecond)
	defer cancel()

	client := redis.NewClient(buildRedisOptions(dataSource))
	defer client.Close()

	if request.Mode == domain.RedisKeySearchModeExact {
		return b.searchExactKey(timeoutCtx, client, request.Query)
	}

	cursor, err := strconv.ParseUint(request.Cursor, 10, 64)
	if request.Cursor == "" {
		cursor = 0
		err = nil
	}
	if err != nil {
		return domain.RedisKeySearchResult{}, fmt.Errorf("invalid Redis cursor: %w", err)
	}

	pattern := redisSearchPattern(request.Mode, request.Query)
	scanCount := int64(request.PageSize * 5)
	rows := make([]domain.RedisKeyRow, 0, request.PageSize)
	var scannedHint int64
	var timedOut bool

	for len(rows) < request.PageSize {
		keys, nextCursor, err := client.Scan(timeoutCtx, cursor, pattern, scanCount).Result()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				timedOut = true
				break
			}
			return domain.RedisKeySearchResult{}, err
		}
		scannedHint += scanCount
		cursor = nextCursor

		for _, key := range keys {
			row, err := b.keyRow(timeoutCtx, client, key)
			if err != nil {
				continue
			}
			rows = append(rows, row)
			if len(rows) >= request.PageSize {
				break
			}
		}
		if cursor == 0 {
			break
		}
	}

	warnings := make([]string, 0)
	if timedOut {
		warnings = append(warnings, "Redis key検索がタイムアウトしました。取得できた範囲を表示しています。")
	}
	if request.Mode == domain.RedisKeySearchModeContains || request.Mode == domain.RedisKeySearchModeSuffix {
		warnings = append(warnings, "部分一致・後方一致はkey空間を広く走査するため、大量key環境では時間がかかる場合があります。")
	}

	return domain.RedisKeySearchResult{
		Rows:        rows,
		Cursor:      strconv.FormatUint(cursor, 10),
		CanGoNext:   cursor != 0,
		TimedOut:    timedOut,
		ScannedHint: scannedHint,
		Warnings:    warnings,
	}, nil
}

func (b *RedisBrowser) GetKeyDetail(
	ctx context.Context,
	dataSource domain.DataSource,
	request domain.RedisKeyDetailRequest,
) (domain.RedisKeyDetail, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(request.TimeoutMS)*time.Millisecond)
	defer cancel()

	client := redis.NewClient(buildRedisOptions(dataSource))
	defer client.Close()

	row, err := b.keyRow(timeoutCtx, client, request.Key)
	if err != nil {
		return domain.RedisKeyDetail{}, err
	}
	if row.Type == "none" {
		return domain.RedisKeyDetail{}, fmt.Errorf("Redis key not found")
	}

	value, truncated, err := redisKeyValue(timeoutCtx, client, request.Key, row.Type)
	if err != nil {
		return domain.RedisKeyDetail{}, err
	}
	warnings := make([]string, 0)
	if truncated {
		warnings = append(warnings, "値が大きいため先頭の一部だけを表示しています。")
	}

	return domain.RedisKeyDetail{
		Key:         row.Key,
		Type:        row.Type,
		TTLSeconds:  row.TTLSeconds,
		MemoryBytes: row.MemoryBytes,
		Value:       value,
		Truncated:   truncated,
		Warnings:    warnings,
	}, nil
}

func (b *RedisBrowser) searchExactKey(
	ctx context.Context,
	client *redis.Client,
	key string,
) (domain.RedisKeySearchResult, error) {
	exists, err := client.Exists(ctx, key).Result()
	if err != nil {
		return domain.RedisKeySearchResult{}, err
	}
	rows := make([]domain.RedisKeyRow, 0, 1)
	if exists > 0 {
		row, err := b.keyRow(ctx, client, key)
		if err != nil {
			return domain.RedisKeySearchResult{}, err
		}
		rows = append(rows, row)
	}
	return domain.RedisKeySearchResult{
		Rows:      rows,
		Cursor:    "0",
		CanGoNext: false,
	}, nil
}

func (b *RedisBrowser) keyRow(ctx context.Context, client *redis.Client, key string) (domain.RedisKeyRow, error) {
	keyType, err := client.Type(ctx, key).Result()
	if err != nil {
		return domain.RedisKeyRow{}, err
	}
	ttl, err := client.TTL(ctx, key).Result()
	if err != nil {
		ttl = -2 * time.Second
	}
	memory, err := client.MemoryUsage(ctx, key).Result()
	if err != nil {
		memory = 0
	}
	return domain.RedisKeyRow{
		Key:         key,
		Type:        keyType,
		TTLSeconds:  int64(ttl / time.Second),
		MemoryBytes: memory,
	}, nil
}

func redisSearchPattern(mode domain.RedisKeySearchMode, query string) string {
	switch mode {
	case domain.RedisKeySearchModePrefix:
		return query + "*"
	case domain.RedisKeySearchModeContains:
		return "*" + query + "*"
	case domain.RedisKeySearchModeSuffix:
		return "*" + query
	case domain.RedisKeySearchModePattern:
		if query == "" {
			return "*"
		}
		return query
	default:
		return query
	}
}

func redisKeyValue(ctx context.Context, client *redis.Client, key string, keyType string) (any, bool, error) {
	switch keyType {
	case "string":
		value, err := client.Get(ctx, key).Result()
		return value, false, err
	case "hash":
		values, err := client.HGetAll(ctx, key).Result()
		if err != nil {
			return nil, false, err
		}
		keys := make([]string, 0, len(values))
		for field := range values {
			keys = append(keys, field)
		}
		sort.Strings(keys)
		rows := make([]map[string]any, 0, min(len(keys), redisValuePreviewLimit))
		for index, field := range keys {
			if index >= redisValuePreviewLimit {
				return rows, true, nil
			}
			rows = append(rows, map[string]any{"field": field, "value": values[field]})
		}
		return rows, false, nil
	case "list":
		length, _ := client.LLen(ctx, key).Result()
		values, err := client.LRange(ctx, key, 0, redisValuePreviewLimit-1).Result()
		if err != nil {
			return nil, false, err
		}
		rows := make([]map[string]any, 0, len(values))
		for index, value := range values {
			rows = append(rows, map[string]any{"index": index, "value": value})
		}
		return rows, length > redisValuePreviewLimit, nil
	case "set":
		values, cursor, err := client.SScan(ctx, key, 0, "*", redisValuePreviewLimit).Result()
		if err != nil {
			return nil, false, err
		}
		sort.Strings(values)
		rows := make([]map[string]any, 0, len(values))
		for _, value := range values {
			rows = append(rows, map[string]any{"member": value})
		}
		return rows, cursor != 0, nil
	case "zset":
		values, err := client.ZRangeWithScores(ctx, key, 0, redisValuePreviewLimit-1).Result()
		if err != nil {
			return nil, false, err
		}
		total, _ := client.ZCard(ctx, key).Result()
		rows := make([]map[string]any, 0, len(values))
		for _, value := range values {
			rows = append(rows, map[string]any{"member": value.Member, "score": value.Score})
		}
		return rows, total > redisValuePreviewLimit, nil
	case "stream":
		values, err := client.XRevRangeN(ctx, key, "+", "-", redisValuePreviewLimit).Result()
		if err != nil {
			return nil, false, err
		}
		total, _ := client.XLen(ctx, key).Result()
		rows := make([]map[string]any, 0, len(values))
		for _, value := range values {
			rows = append(rows, map[string]any{"id": value.ID, "values": value.Values})
		}
		return rows, total > redisValuePreviewLimit, nil
	case "none":
		return nil, false, fmt.Errorf("Redis key not found")
	default:
		return nil, false, fmt.Errorf("unsupported Redis key type: %s", keyType)
	}
}
