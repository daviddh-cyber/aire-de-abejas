# la configuracion esta en .env, el mismo archivo que lee Docker Compose
include .env

# sin esto, `make` a secas correria la primera regla del archivo; asi muestra la ayuda
.DEFAULT_GOAL := help

# si falta el .env, make lo crea desde .env.example (sin prerrequisitos para no pisar uno que ya existe)
.env:
	@cp .env.example .env
	@echo "-> Se creó .env a partir de .env.example: completá BOOKING_URL con el link de cal.com"

# go.sum guarda las sumas de verificacion de las dependencias; si falta o cambio go.mod, go mod tidy lo arma
go.sum: go.mod
	@go mod tidy

BINARY := bin/airedeabejas

# las variables de .env que recibe la aplicacion
APP_ENV := ADDR="$(ADDR)" BOOKING_URL="$(BOOKING_URL)"

.PHONY: help dev watch generate build test fmt docker-up docker-down docker-logs clean

## help: muestra esta lista
help:
	@grep -E '^## ' Makefile | sed 's/^## /  /'

## dev: genera las vistas y levanta la aplicación en http://localhost:8080 (Ctrl+C para terminar)
dev: generate
	@$(APP_ENV) go run ./cmd/server

## watch: como dev, pero al guardar un .templ o un .go recarga solo; abrir http://localhost:7331
watch: go.sum
	@$(APP_ENV) go tool templ generate --watch --proxy="http://localhost$(ADDR)" --cmd="go run ./cmd/server"

## generate: genera los _templ.go a partir de views/*.templ
generate: go.sum
	@go tool templ generate

## build: compila el binario en bin/
build: generate
	@go build -o $(BINARY) ./cmd/server

## test: corre todos los tests
test: generate
	@go test ./...

## fmt: formatea el código Go y los .templ
fmt: go.sum
	@go fmt ./...
	@go tool templ fmt views

## docker-up: levanta la versión de producción (aplicación + Caddy con HTTPS) en segundo plano
docker-up:
	@docker compose up -d --build

## docker-down: frena los contenedores (no borra los certificados de Caddy)
docker-down:
	@docker compose down

## docker-logs: muestra los logs de los contenedores (Ctrl+C para salir)
docker-logs:
	@docker compose logs -f

## clean: borra el binario y el código generado
clean:
	@rm -rf bin views/*_templ.go views/*_templ.txt
