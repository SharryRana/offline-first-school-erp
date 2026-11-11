# School ERP Monorepo

Production-grade, offline-first School ERP platform.

## Phase 0 Scope

This repository currently implements **Phase 0 - Project Foundation**:

- Monorepo structure
- API service foundation (Go)
- Desktop foundation (Vue + TypeScript + Vite; Tauri-ready shell)
- Docker Compose stack (PostgreSQL, Valkey, MinIO)
- Migration and seed tooling
- Logging, correlation IDs, API response conventions
- Auth skeleton
- Tests, linting, formatting, CI
- Core architecture and deployment documentation

## Quick Start

1. Copy environment file:

```bash
cp .env.example .env
```

2. Start infrastructure:

```bash
docker compose -f deploy/docker/docker-compose.yml up -d
```

3. Run API migrations and seeds:

```bash
cd services/api
go run ./cmd/migrate up
go run ./cmd/seed
```

4. Start API:

```bash
go run ./cmd/api
```

5. Start desktop foundation:

```bash
npm install
npm run dev --workspace apps/desktop
```

## Validation Commands

```bash
npm run lint
npm run test
npm run build
cd services/api && go test ./... && go build ./...
```
