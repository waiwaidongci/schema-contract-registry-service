#!/usr/bin/env sh
set -eu
SCHEMA_HTTP_ADDR="${SCHEMA_HTTP_ADDR:-:8099}" go run ./cmd/schema-registry
