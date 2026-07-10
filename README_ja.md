# Multi DB Manager

Multi DB Manager は、複数のデータベース製品を単一の Web UI から閲覧・操作するための開発用ツールです。

このアプリケーションは、Go バックエンドから配信される SvelteKit SPA として構成されています。配布時は、フロントエンドの静的ファイルを Go の単一バイナリに埋め込みます。

このプロジェクトは現在開発中です。主に開発・調査用途を想定しています。通常利用では Docker Hub で公開している Docker image を使う想定で、このリポジトリに付属する Docker Compose は本プロジェクト自体の開発と sample database を使った動作確認用です。

公開済みの Docker image は Docker Hub で配布しています。

https://hub.docker.com/r/toshislab/multi-db-manager

## 機能

- データベース接続プロファイルの管理
- データベース接続テスト
- データベースのサマリ、オブジェクト、構造、レコードの閲覧
- SQL またはデータベース固有のコンソールコマンド実行
- よく使うクエリの保存
- UI 言語の日本語・英語切り替え
- ライトテーマ・ダークテーマ切り替え
- multi-architecture Docker image のビルド

## 対応データベース

| Driver | オブジェクト閲覧 | 構造 | データ表示 | コンソール | 備考 |
| --- | --- | --- | --- | --- | --- |
| MySQL | table、view | 対応 | tabular | SQL | ER 図対応 |
| PostgreSQL | table、view | 対応 | tabular | SQL | ER 図対応 |
| SQLite | table、view | 対応 | tabular | SQL | ER 図対応 |
| MongoDB | collection | サンプルベース推定 | document | JSON コマンド | ER 図は非表示 |
| Redis | Key Browser | 対象外 | key detail | 未実装 | KEYS ではなく SCAN を使用 |

Valkey、AWS SQS、Elasticsearch/OpenSearch、Cassandra は将来候補です。

## アーキテクチャ

- フロントエンド: TypeScript、SvelteKit、`adapter-static` による SPA 出力
- バックエンド: Go、Echo、uber-go/fx
- 設定保存: JSON ファイル
- 内部補助データ保存: GORM と `github.com/glebarez/sqlite` による SQLite
- 配布形式: フロントエンド assets を埋め込んだ Go バイナリ

主なディレクトリ:

```text
backend/   Go backend
frontend/  SvelteKit frontend
docker/    開発用 nginx/frontend home config
dist/      ビルド出力
```

## 必要なもの

- Docker
- Docker Compose
- Docker Buildx。image build で使用します

本プロジェクト自体のローカル開発は Docker Compose 経由で行う想定です。標準的な開発フローでは、ホスト側に Go や Node を直接インストールする必要はありません。

## 設定

実行時設定は `config.json` に保存されます。

example ファイルからローカル設定を作成します。

```bash
cp config.example.json config.json
```

設定例:

```json
{
  "datasources": [
    {
      "id": 1,
      "name": "MySQL Sample",
      "driver": "mysql",
      "host": "mysql",
      "port": 3306,
      "database": "app",
      "username": "app",
      "password": "password"
    }
  ],
  "language": "en",
  "theme": "light"
}
```

`language` は `ja` または `en` を指定できます。

`theme` は `light` または `dark` を指定できます。

注意: 現時点では datasource の password は `config.json` に平文保存されます。実際の認証情報を commit しないでください。

## 開発

付属の Docker Compose 環境は本プロジェクトの開発用です。アプリケーションと sample database をまとめてローカル開発環境として起動します。

開発環境を起動します。

```bash
make dev
```

以下を開きます。

```text
http://localhost:8012
```

Compose 環境では以下が起動します。

- host port `8012` の nginx reverse proxy
- SvelteKit frontend dev server
- Go backend server
- host port `13306` の MySQL sample database
- host port `15432` の PostgreSQL sample database
- host port `17017` の MongoDB sample database
- host port `16379` の Redis sample database

nginx proxy のルーティング:

```text
/    -> frontend:5173
/api -> backend:3000/api
```

sample data を投入します。

```bash
make seed-sample
```

個別の database だけに投入することもできます。

```bash
make seed-sample-mysql
make seed-sample-postgres
make seed-sample-mongodb
make seed-sample-redis
```

開発環境を停止します。

```bash
make clean
```

## ビルド

frontend をビルドして backend に埋め込み、`dist/` 配下に Go バイナリを出力します。

```bash
make build
```

Darwin arm64 バイナリをビルドします。

```bash
make build-darwin-arm64
```

## Docker Image

公開 image:

```text
toshislab/multi-db-manager
```

Docker Hub:

https://hub.docker.com/r/toshislab/multi-db-manager

multi-architecture OCI image archive をビルドします。

```bash
make image
```

デフォルトでは以下が作成されます。

```text
dist/multi-db-manager-latest.oci.tar
```

デフォルトの image 設定:

```text
IMAGE_NAME=multi-db-manager
IMAGE_TAG=latest
IMAGE_PLATFORMS=linux/amd64,linux/arm64
```

ローカル Docker に現在の architecture 用 image を読み込みます。

```bash
make image-load
```

multi-architecture image を Docker Hub に push します。

```bash
docker login
IMAGE_NAME=<dockerhub-user-or-org>/multi-db-manager make image-push
```

version tag を指定して push します。

```bash
IMAGE_NAME=<dockerhub-user-or-org>/multi-db-manager IMAGE_TAG=0.1.0 make image-push
```

image を実行します。

```bash
docker run --rm -p 8080:8080 \
  -v "$(pwd)/data:/data" \
  toshislab/multi-db-manager:latest
```

image は以下の設定を使用します。

```text
APP_HTTP_ADDR=:8080
APP_CONFIG_PATH=/data/config.json
APP_INTERNAL_DB_DSN=/data/app.db
```

`config.json` と内部 SQLite database を永続化するため、`/data` を mount してください。

## 環境変数

| Name | Default | Description |
| --- | --- | --- |
| `APP_HTTP_ADDR` | `:8080` | backend listen address |
| `APP_CONFIG_PATH` | `config.json` | JSON config file path |
| `APP_INTERNAL_DB_DSN` | `data/app.db` | internal SQLite database path |

Docker Compose では、backend は `:3000` で listen し、`/workspace/config.json` を使い、補助 SQLite data を `/opt/app/data/app.db` に保存します。

## API

公開 backend API はすべて `/api` 配下にあります。

主な endpoint:

- `GET /api/health`
- `GET /api/settings`
- `PUT /api/settings`
- `GET /api/data-sources`
- `POST /api/data-sources`
- `POST /api/data-sources/test-connection`
- `GET /api/data-sources/:id/summary`
- `GET /api/data-sources/:id/data-objects`
- `GET /api/data-sources/:id/data-object-structure`
- `POST /api/data-sources/:id/data-object-records`
- `POST /api/data-sources/:id/query`
- `GET /api/data-sources/:id/saved-queries`
- `POST /api/data-sources/:id/saved-queries`

## 現在の制限

- 認証、ユーザー、ロールベースアクセス制御は未実装です。
- datasource の password は現時点では `config.json` に平文保存されます。
- SSH tunnel は未実装です。
- read-only mode とユーザー別 query 権限は未実装です。
- Redis console execution は未実装です。
- MongoDB の構造は sample document から推定しており、厳密な schema ではありません。

## ライセンス

現時点では license file は含まれていません。
