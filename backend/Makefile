.PHONY: dev run build migrate

dev:
	CompileDaemon \
		-directory="." \
		-build="go build -o tmp/main cmd/server/main.go" \
		-command="./tmp/main" \
		-include="*.go" \
		-exclude-dir="bin" \
		-exclude-dir="tmp" \
		-exclude-dir="vendor"

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

migrate:
	go run cmd/migrate/main.go