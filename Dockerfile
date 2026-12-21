# sqlc se toma de su imagen oficial: la de Go no lo trae
FROM sqlc/sqlc:1.31.1 AS sqlc

# etapa 1: compila la aplicacion con todas las herramientas de Go
FROM golang:1.26 AS build
WORKDIR /src
COPY --from=sqlc /workspace/sqlc /usr/local/bin/sqlc

# primero solo las dependencias: Docker guarda esta capa y no las vuelve a bajar si go.mod y go.sum no cambian
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 arma un binario que no depende de las bibliotecas del sistema;
# -trimpath y -ldflags="-s -w" lo achican sacando rutas locales y datos de depuracion
RUN sqlc generate \
	&& go tool templ generate \
	&& CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# etapa 2: solo el binario sobre una imagen minima, sin shell y con un usuario sin privilegios
# los estilos, htmx, las imagenes y las migraciones van dentro del binario (go:embed)
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
