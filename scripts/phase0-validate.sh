#!/usr/bin/env bash
set -euo pipefail

npm install
npm run lint
npm run test
npm run build

pushd services/api >/dev/null
go test ./...
go build ./...
popd >/dev/null

echo "Phase 0 validation complete"
