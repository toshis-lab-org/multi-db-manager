.PHONY: dev build-frontend embed-frontend build-backend build-backend-darwin-arm64 build build-darwin-arm64 image image-load image-push seed-sample-mysql seed-sample-postgres seed-sample-mongodb seed-sample-redis seed-sample clean

IMAGE_NAME ?= multi-db-manager
IMAGE_TAG ?= latest
IMAGE ?= $(IMAGE_NAME):$(IMAGE_TAG)
IMAGE_PLATFORMS ?= linux/amd64,linux/arm64
IMAGE_ARCHIVE ?= dist/$(IMAGE_NAME)-$(IMAGE_TAG).oci.tar
IMAGE_PROVENANCE ?= false

dev:
	docker compose up

build-frontend:
	docker compose run --rm frontend npm run build

embed-frontend: build-frontend
	rm -rf backend/internal/infrastructure/static/frontend_dist
	mkdir -p backend/internal/infrastructure/static/frontend_dist
	printf '\n' > backend/internal/infrastructure/static/frontend_dist/.gitkeep
	cp -R frontend/build/. backend/internal/infrastructure/static/frontend_dist/

build-backend:
	docker compose run --rm backend go build -o /dist/multi-db-manager ./cmd/server

build-backend-darwin-arm64:
	docker compose run --rm backend sh -lc "GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 /usr/local/go/bin/go build -o /dist/multi-db-manager-darwin-arm64 ./cmd/server"

build: embed-frontend build-backend

build-darwin-arm64: embed-frontend build-backend-darwin-arm64

image:
	mkdir -p dist
	docker buildx build --platform $(IMAGE_PLATFORMS) --tag $(IMAGE) --provenance=$(IMAGE_PROVENANCE) --output type=oci,dest=$(IMAGE_ARCHIVE) .

image-load:
	docker buildx build --tag $(IMAGE) --provenance=$(IMAGE_PROVENANCE) --load .

image-push:
	docker buildx build --platform $(IMAGE_PLATFORMS) --tag $(IMAGE) --provenance=$(IMAGE_PROVENANCE) --push .

seed-sample-mysql:
	docker compose exec -T mysql mysql -uroot -ppassword app < data/sample/mysql.sql

seed-sample-postgres:
	docker compose exec -T postgres psql -U app -d app < data/sample/postgres.sql

seed-sample-mongodb:
	docker compose exec -T mongodb mongosh --quiet -u root -p password --authenticationDatabase admin app < data/sample/mongodb.js

seed-sample-redis:
	docker compose exec -T -e REDIS_HOST=127.0.0.1 -e REDIS_PORT=6379 redis sh < data/sample/redis.sh

seed-sample: seed-sample-mysql seed-sample-postgres seed-sample-mongodb seed-sample-redis

clean:
	docker compose down
