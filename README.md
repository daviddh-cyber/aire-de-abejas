# Aire de Abejas

Sitio web de **Aire de Abejas**, un emprendimiento donde se respira el aire de
colmenas vivas. La página presenta la experiencia y permite reservar turnos.
Más adelante también se va a poder pagar online.

> **Estado: paso 1 de 4.** Está armado el sitio informativo. Mientras se
> desarrolla el sistema de turnos propio, el botón "Reservar" lleva a cal.com.

## Tecnologías

| Parte | Tecnología | Por qué |
|---|---|---|
| Servidor | Go (`net/http`, sin framework) | Un solo binario que consume pocos MB de RAM y entra en el servidor más barato |
| Vistas | [templ](https://templ.guide/) | El HTML se arma en el servidor y el compilador revisa los tipos de los datos de cada componente |
| Interactividad | [HTMX](https://htmx.org/) 4 | Actualiza partes de la página sin recargarla y sin escribir JavaScript. Se usa desde el paso 2 |
| Producción | Docker Compose + [Caddy](https://caddyserver.com/) | Caddy saca y renueva solo el certificado HTTPS |

Próximamente: PostgreSQL + sqlc para los turnos y Mercado Pago Checkout Pro
para los pagos.

Algunas decisiones de diseño:

- **Sin React:** la página es casi toda contenido, más un formulario de reserva.
  Armar el HTML en el servidor la hace más liviana y más simple de mantener.
- **Archivos estáticos dentro del binario** (`go:embed`): el servidor es un
  único archivo y no depende de la carpeta desde la que se lo ejecute.
- **HTMX servido desde el propio sitio**, no desde una CDN, para no depender de
  otro servicio.

## Estructura

```
cmd/server/          punto de entrada: configuración, servidor y apagado ordenado
internal/business/   datos del emprendimiento (dirección, horario, contacto)
internal/config/     configuración desde variables de entorno
internal/handler/    rutas y respuestas HTTP (con tests)
internal/middleware/ log de cada pedido
views/               componentes templ y contenido de la galería y las preguntas
static/              estilos, htmx e imágenes (van dentro del binario)
```

## Requisitos

- Linux (o WSL2 en Windows)
- Go 1.26 o más nuevo
- make
- Docker con Compose v2 (solo para la versión de producción)

No hace falta instalar templ: está declarado como herramienta en `go.mod` y se
ejecuta con `go tool templ`, con la misma versión que la biblioteca.

## Cómo correrlo

```bash
make dev
```

La primera vez:

1. Crea `.env` a partir de `.env.example`. Hay que completar `BOOKING_URL`
   con el link de cal.com: la aplicación no arranca sin un link `https://` válido.
2. Baja las dependencias y arma `go.sum`.
3. Genera las vistas.

La página queda en http://localhost:8080.

| Comando | Qué hace |
|---|---|
| `make dev` | Genera las vistas y levanta la aplicación |
| `make watch` | Igual que `dev`, pero se recarga sola al guardar (abrir http://localhost:7331) |
| `make test` | Corre los tests |
| `make build` | Compila el binario en `bin/` |
| `make fmt` | Formatea el código Go y los `.templ` |
| `make docker-up` / `docker-down` | Levanta o frena la versión de producción |
| `make` | Muestra la lista de comandos |

## Contenido a completar

Todo lo que falta definir dice `COMPLETAR`. Para encontrarlo:

```bash
grep -rn COMPLETAR --include='*.go' --include='*.templ' --include='.env*' .
```

- **Datos de contacto, dirección y horario:** `internal/business/info.go`.
- **Fotos de la galería y preguntas frecuentes:** `views/content.go`. Las fotos
  van en `static/img`, en WebP y de no más de 1600 px de ancho.
- **Textos de cada sección:** `views/home.templ`.
- **Colores y tipografías:** las variables al principio de `static/css/styles.css`.

## Producción

En el servidor, con Docker instalado y el dominio apuntando a su IP:

1. Copiar `.env.example` a `.env` y completar `BOOKING_URL` y `DOMAIN`.
2. Correr `make docker-up`.

Caddy recibe los pedidos en los puertos 80 y 443, saca el certificado HTTPS
y se los pasa a la aplicación, que no queda expuesta directamente.

## Plan

- [x] **Paso 1:** sitio informativo, con la reserva por cal.com
- [ ] **Paso 2:** turnos propios con PostgreSQL. Franjas de 30 minutos con 2 lugares cada una, el horario configurable y tests de concurrencia
- [ ] **Paso 3:** pago con Mercado Pago (webhook con firma verificada), panel de administración y emails
- [ ] **Paso 4:** ajustes con uso real
