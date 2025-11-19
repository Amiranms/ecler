#!/bin/bash
cd "$(dirname "$0")"
export $(cat ../.env | grep -v '^#' | xargs)
export DB_PASSWORD=${POSTGRES_PASSWORD}
export DB_USER=${POSTGRES_USER:-postgres}
export DB_NAME=${POSTGRES_DB}
export DB_PORT=5433
go run .