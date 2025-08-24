# Use standalone Atlas CLI (recommended)
ATLAS    = atlas

include .env
export $(shell sed 's/=.*//' .env)

DBURL = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=$(POSTGRES_SSLMODE)&search_path=public

run:
	go run ./cmd/api/main.go

generate-ent:
	go generate ./ent

# Generate new migration from Ent schema
# Usage: make migrate-diff name=initial
migrate-diff: generate-ent
	$(ATLAS) migrate diff $(name) \
		--to "ent://./ent/schema" \
		--dir "file://migrations" \
		--dev-url "docker://postgres/17"

# Apply all pending migrations
migrate-apply:
	$(ATLAS) migrate apply \
		--dir "file://migrations" \
		--url "$(DBURL)"

# Show migration status
migrate-status:
	$(ATLAS) migrate status \
		--dir "file://migrations" \
		--url "$(DBURL)"

swagger:
	swag init -g cmd/api/main.go -o docs

.PHONY: run migrate-diff migrate-apply migrate-status
