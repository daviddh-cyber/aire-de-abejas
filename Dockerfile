# etapa 1: compila la aplicacion con todas las herramientas de Go
FROM golang:1.26 AS build
WORKDIR /src

# primero solo las dependencias: Docker guarda esta capa y no las vuelve a bajar si go.mod y go.sum no cambian
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 arma un binario que no depende de las bibliotecas del sistema;
# -trimpath y -ldflags="-s -w" lo achican sacando rutas locales y datos de depuracion
RUN go tool templ generate \
	&& CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# etapa 2: solo el binario sobre una imagen minima, sin shell y con un usuario sin privilegios
# los estilos, htmx y las imagenes van dentro del binario (go:embed), asi que no hace falta copiar nada mas
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
