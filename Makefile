# la configuracion esta en .env, el mismo archivo que lee Docker Compose
include .env

# sin esto, `make` a secas correria la primera regla del archivo; asi muestra la ayuda
.DEFAULT_GOAL := help

# si falta el .env, make lo crea desde .env.example (sin prerrequisitos para no pisar uno que ya existe)
.env:
	@cp .env.example .env
	@echo "-> Se creó .env a partir de .env.example: cambiá POSTGRES_PASSWORD"

BINARY := bin/airedeabejas

# la aplicacion corre en la compu y llega a la base del contenedor por el puerto publicado
DATABASE_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(DB_PORT)/$(POSTGRES_DB)?sslmode=disable

# las variables que recibe la aplicacion
APP_ENV := ADDR="$(ADDR)" BOOKING_URL="$(BOOKING_URL)" DATABASE_URL="$(DATABASE_URL)"

.PHONY: help dev watch generate build test fmt check-env db-up db-stop db-shell db-reset docker-up docker-down docker-logs clean

## help: muestra esta lista
help:
	@grep -E '^## ' Makefile | sed 's/^## /  /'

## dev: levanta la base, genera el código y arranca la aplicación en http://localhost:8080 (Ctrl+C para terminar)
dev: generate db-up
	@$(APP_ENV) go run ./cmd/server

## watch: como dev, pero al guardar un .templ o un .go recarga solo; abrir http://localhost:7331
watch: generate db-up
	@$(APP_ENV) go tool templ generate --watch --proxy="http://localhost$(ADDR)" --cmd="go run ./cmd/server"

## generate: genera db/sqlc (desde db/migrations y db/queries) y los _templ.go (desde views/*.templ)
# go mod tidy va despues de sqlc porque el codigo importa db/sqlc, que recien existe al generarlo
generate:
	@command -v sqlc >/dev/null || { echo "-> Falta sqlc (el mismo de la materia): https://docs.sqlc.dev/en/latest/overview/install.html"; exit 1; }
	@sqlc generate
	@go mod tidy
	@go tool templ generate

## build: compila el binario en bin/
build: generate
	@go build -o $(BINARY) ./cmd/server

## test: corre todos los tests (no necesitan la base ni Docker)
test: generate
	@go test ./...

## fmt: formatea el código Go y los .templ
fmt: generate
	@go fmt ./...
	@go tool templ fmt views

# avisa si al .env le faltan las variables de la base (los .env del paso 1 no las tienen)
check-env:
	@test -n "$(POSTGRES_USER)" -a -n "$(POSTGRES_PASSWORD)" -a -n "$(POSTGRES_DB)" -a -n "$(DB_PORT)" || \
		{ echo "-> Faltan variables en .env: copiá POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB y DB_PORT desde .env.example"; exit 1; }

## db-up: levanta solo la base en Docker y espera a que esté lista (los datos se guardan entre corridas)
db-up: check-env
	@docker compose up -d --wait db

## db-stop: frena la base sin borrar los datos
db-stop:
	@docker compose stop db

## db-shell: abre psql en la base (\q para salir)
db-shell: check-env
	@docker compose exec db psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

## db-reset: BORRA la base con todas las reservas (pide confirmación)
db-reset:
	@read -p "Esto borra la base con todas las reservas. Escribí 'borrar' para seguir: " answer; \
		[ "$$answer" = "borrar" ] || { echo "Cancelado."; exit 1; }
	@docker compose rm -s -f db
	@docker volume rm airedeabejas_pgdata
	@echo "-> Base borrada: la próxima vez que arranque la aplicación se vuelven a aplicar las migraciones."

## docker-up: levanta la versión de producción (base + aplicación + Caddy con HTTPS) en segundo plano
docker-up: check-env
	@docker compose up -d --build

## docker-down: frena los contenedores (no borra la base ni los certificados de Caddy)
docker-down:
	@docker compose down

## docker-logs: muestra los logs de los contenedores (Ctrl+C para salir)
docker-logs:
	@docker compose logs -f

## clean: borra el binario y el código generado
clean:
	@rm -rf bin db/sqlc views/*_templ.go views/*_templ.txt
