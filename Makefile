.PHONY: up down logs shell api web generate proto-lint proto-breaking fmt

up:
	docker compose up -d --build db workspace

down:
	docker compose down

logs:
	docker compose logs -f db workspace

shell:
	docker compose exec workspace bash

api:
	docker compose exec workspace go run ./cmd/api

web:
	docker compose exec workspace npm --prefix web start -- --host 0.0.0.0

generate:
	docker compose exec workspace npm exec --prefix web -- buf generate

proto-lint:
	docker compose exec workspace npm exec --prefix web -- buf lint

proto-breaking:
	docker compose exec workspace npm exec --prefix web -- buf breaking --against '.git#branch=main'

fmt:
	docker compose exec workspace gofmt -w $$(find cmd internal -name '*.go' -type f)
