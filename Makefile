.PHONY: install dev build start lint api-dev api-build api-test api-tidy prisma-generate prisma-migrate prisma-deploy prisma-studio compose-up compose-down compose-logs

install:
	npm install

dev:
	npm run dev

build:
	npm run build

start:
	npm run start

lint:
	npm run lint

api-dev:
	cd services/api && go run ./cmd/api

api-build:
	cd services/api && go build -o bin/api ./cmd/api

api-test:
	cd services/api && go test ./...

api-tidy:
	cd services/api && go mod tidy

prisma-generate:
	npx prisma generate

prisma-migrate:
	npx prisma migrate dev

prisma-deploy:
	npx prisma migrate deploy

prisma-studio:
	npx prisma studio

compose-up:
	docker compose --env-file .env -f deploy/docker-compose.yml up -d --build

compose-down:
	docker compose --env-file .env -f deploy/docker-compose.yml down

compose-logs:
	docker compose --env-file .env -f deploy/docker-compose.yml logs -f
