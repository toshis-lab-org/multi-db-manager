# Multi DB Manager

Multi DB Manager is a development-oriented web UI for browsing and operating multiple database products through a single interface.

The app is built as a SvelteKit SPA served by a Go backend. For distribution, the frontend static files are embedded into a single Go binary.

This project is currently under active development. It is primarily intended for development and inspection workflows. For normal use, use the published Docker image from Docker Hub; the Compose file in this repository is for developing this project and testing it with bundled sample databases.

Published Docker images are available on Docker Hub:

https://hub.docker.com/r/toshislab/multi-db-manager

## Features

- Manage database connection profiles
- Test database connections
- Browse database summaries, objects, structures, and records
- Execute SQL or database-specific console commands
- Save frequently used queries
- Switch UI language between Japanese and English
- Switch light and dark themes
- Build a multi-architecture Docker image

## Supported Databases

| Driver | Object Browsing | Structure | Data View | Console | Notes |
| --- | --- | --- | --- | --- | --- |
| MySQL | Tables, views | Yes | Tabular | SQL | ER diagram support |
| PostgreSQL | Tables, views | Yes | Tabular | SQL | ER diagram support |
| SQLite | Tables, views | Yes | Tabular | SQL | ER diagram support |
| MongoDB | Collections | Sample-based inference | Documents | JSON commands | ER diagrams are not shown |
| Redis | Key browser | Not applicable | Key details | Not implemented | Uses SCAN, not KEYS |

Planned or candidate targets include Valkey, AWS SQS, Elasticsearch/OpenSearch, and Cassandra.

## Architecture

- Frontend: TypeScript, SvelteKit, SPA output via `adapter-static`
- Backend: Go, Echo, uber-go/fx
- Configuration storage: JSON file
- Internal auxiliary storage: SQLite via GORM and `github.com/glebarez/sqlite`
- Distribution: Go binary with embedded frontend assets

Main directories:

```text
backend/   Go backend
frontend/  SvelteKit frontend
docker/    Development nginx/frontend home config
dist/      Build output
```

## Requirements

- Docker
- Docker Compose
- Docker Buildx, for image builds

Project development is expected to run through Docker Compose. You do not need Go or Node installed directly on the host for the standard development flow.

## Configuration

Runtime settings are stored in `config.json`.

Create a local config from the example file:

```bash
cp config.example.json config.json
```

Example shape:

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

Supported `language` values are `ja` and `en`.

Supported `theme` values are `light` and `dark`.

Important: datasource passwords are currently stored as plain text in `config.json`. Do not commit real credentials.

## Development

The included Docker Compose environment is for developing this project. It starts the application and sample databases in one local development environment.

Start the development environment:

```bash
make dev
```

Open:

```text
http://localhost:8012
```

The Compose environment starts:

- nginx reverse proxy on host port `8012`
- SvelteKit frontend dev server
- Go backend server
- MySQL sample database on host port `13306`
- PostgreSQL sample database on host port `15432`
- MongoDB sample database on host port `17017`
- Redis sample database on host port `16379`

The nginx proxy routes:

```text
/    -> frontend:5173
/api -> backend:3000/api
```

Seed sample data:

```bash
make seed-sample
```

You can also seed individual databases:

```bash
make seed-sample-mysql
make seed-sample-postgres
make seed-sample-mongodb
make seed-sample-redis
```

Stop the development environment:

```bash
make clean
```

## Build

Build the frontend, embed it into the backend, and produce a Go binary under `dist/`:

```bash
make build
```

Build a Darwin arm64 binary:

```bash
make build-darwin-arm64
```

## Docker Image

The public image is published at:

```text
toshislab/multi-db-manager
```

Docker Hub:

https://hub.docker.com/r/toshislab/multi-db-manager

Build a multi-architecture OCI image archive:

```bash
make image
```

By default this creates:

```text
dist/multi-db-manager-latest.oci.tar
```

Default image settings:

```text
IMAGE_NAME=multi-db-manager
IMAGE_TAG=latest
IMAGE_PLATFORMS=linux/amd64,linux/arm64
```

Load a local single-architecture image into Docker:

```bash
make image-load
```

Push a multi-architecture image to Docker Hub:

```bash
docker login
IMAGE_NAME=<dockerhub-user-or-org>/multi-db-manager make image-push
```

Push a versioned tag:

```bash
IMAGE_NAME=<dockerhub-user-or-org>/multi-db-manager IMAGE_TAG=0.1.0 make image-push
```

Run the image:

```bash
docker run --rm -p 8080:8080 \
  -v "$(pwd)/data:/data" \
  toshislab/multi-db-manager:latest
```

The image uses:

```text
APP_HTTP_ADDR=:8080
APP_CONFIG_PATH=/data/config.json
APP_INTERNAL_DB_DSN=/data/app.db
```

Mount `/data` to persist `config.json` and the internal SQLite database.

## Environment Variables

| Name | Default | Description |
| --- | --- | --- |
| `APP_HTTP_ADDR` | `:8080` | Backend listen address |
| `APP_CONFIG_PATH` | `config.json` | JSON config file path |
| `APP_INTERNAL_DB_DSN` | `data/app.db` | Internal SQLite database path |

In Docker Compose, the backend listens on `:3000`, uses `/workspace/config.json`, and stores auxiliary SQLite data at `/opt/app/data/app.db`.

## API

All public backend APIs are under `/api`.

Key endpoints include:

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

## Current Limitations

- Authentication, users, and role-based access control are not implemented.
- Datasource passwords are currently stored as plain text in `config.json`.
- SSH tunnels are not implemented.
- Read-only mode and per-user query permissions are not implemented.
- Redis console execution is not implemented.
- MongoDB structure is inferred from sample documents and is not a strict schema.

## License

No license file is currently included.
