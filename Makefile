# Install atlas and sqlc
.PHONY: install-tools
install-tools:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	curl -sSf https://atlasgo.sh | sh

# Compose up, detach
.PHONY: upd
upd:
	docker-compose up -d

# Compose down, remove volumes
.PHONY: downv
downv:
	docker-compose down -v

# Create a new migration
.PHONY: migrate-create
migrate-create:
	atlas migrate diff $(name) \
		--dir "file://migrations" \
		--to "file://schema/schema.sql" \
		--dev-url "docker://postgres/17"
