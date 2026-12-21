# Aire de Abejas

Sitio web de **Aire de Abejas**, un emprendimiento donde se respira el aire de
colmenas vivas. La página presenta la experiencia y tiene un sistema de turnos
propio. Más adelante también se va a poder pagar online.

> **Estado: paso 2 de 4.** Está el sitio informativo y el sistema de turnos.
> Hasta que se sume el pago (paso 3), el sitio publicado sigue llevando a
> cal.com: el sistema propio se activa dejando `BOOKING_URL` vacío.

## Tecnologías

| Parte | Tecnología | Por qué |
|---|---|---|
| Servidor | Go (`net/http`, sin framework) | Un solo binario que consume pocos MB de RAM y entra en el servidor más barato |
| Vistas | [templ](https://templ.guide/) | El HTML se arma en el servidor y el compilador revisa los tipos de los datos de cada componente |
| Interactividad | [HTMX](https://htmx.org/) 4 | Al elegir personas o día, se actualizan los horarios sin recargar la página y sin escribir JavaScript |
| Base de datos | PostgreSQL + [sqlc](https://sqlc.dev/) | sqlc genera el código Go a partir del SQL, con tipos revisados al compilar |
| Producción | Docker Compose + [Caddy](https://caddyserver.com/) | Caddy saca y renueva solo el certificado HTTPS |

Próximamente: Mercado Pago Checkout Pro para los pagos.

Algunas decisiones de diseño:

- **Sin React:** la página es casi toda contenido, más un formulario de reserva.
  Armar el HTML en el servidor la hace más liviana y más simple de mantener.
- **Nunca se pasa del cupo:** al reservar, la franja se bloquea en la base
  (`pg_advisory_xact_lock`) mientras se cuentan los lugares. Así, si dos
  personas reservan el último lugar al mismo tiempo, la segunda espera a que
  termine la primera y recibe "se acaba de ocupar". Probado con 20 reservas
  simultáneas sobre la misma franja: sin el bloqueo se anotaban 12 personas
  en una franja de 2.
- **El horario está en la base, no en el código** (tabla `shift`): sumar el
  turno mañana es agregar un rango, no cambiar el programa.
- **Las reglas de los turnos no dependen de la base:** `internal/booking`
  recibe la base a través de una interfaz, así que sus tests usan un
  repositorio en memoria y corren sin Docker.
- **Migraciones propias y embebidas:** la aplicación aplica sola, al arrancar,
  los `.sql` de `db/migrations` que falten, cada uno en una transacción.
- **Archivos estáticos y migraciones dentro del binario** (`go:embed`): el
  servidor es un único archivo.
- **HTMX servido desde el propio sitio**, no desde una CDN, para no depender de
  otro servicio.

## Estructura

```
cmd/server/           punto de entrada: configuración, base, migraciones, servidor y apagado ordenado
db/migrations/        esquema de la base, en orden (0001_..., 0002_...)
db/queries/           consultas SQL de las que sqlc genera db/sqlc
internal/booking/     reglas de los turnos: franjas, cupo, anticipación, validación (con tests)
internal/repository/  la base para booking, con las consultas de sqlc
internal/database/    conexión y migraciones
internal/business/    datos del emprendimiento (dirección, horario, contacto)
internal/config/      configuración desde variables de entorno
internal/handler/     rutas y respuestas HTTP (con tests)
internal/middleware/  log de cada pedido
views/                componentes templ
static/               estilos, htmx e imágenes (van dentro del binario)
```

## Requisitos

- Linux (o WSL2 en Windows)
- Go 1.26 o más nuevo
- make
- Docker con Compose v2
- [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html)

No hace falta instalar templ: está declarado como herramienta en `go.mod` y se
ejecuta con `go tool templ`, con la misma versión que la biblioteca.

## Cómo correrlo

```bash
make dev
```

La primera vez crea `.env` a partir de `.env.example`. Después, cada vez:

1. Genera el código de sqlc y de templ.
2. Levanta PostgreSQL en Docker, en el puerto 5433 de la compu (no choca con el 5432 de otros proyectos).
3. Arranca la aplicación, que aplica las migraciones que falten.

La página queda en http://localhost:8080 y los turnos en http://localhost:8080/turnos.
Los datos de la base se guardan entre corridas.

| Comando | Qué hace |
|---|---|
| `make dev` | Genera el código, levanta la base y arranca la aplicación |
| `make watch` | Igual que `dev`, pero se recarga sola al guardar (abrir http://localhost:7331) |
| `make test` | Corre los tests (no necesitan la base) |
| `make db-shell` | Abre `psql` en la base |
| `make db-stop` | Frena la base sin borrar los datos |
| `make db-reset` | Borra la base con todas las reservas (pide confirmación) |
| `make build` | Compila el binario en `bin/` |
| `make fmt` | Formatea el código Go y los `.templ` |
| `make docker-up` / `docker-down` | Levanta o frena la versión de producción |
| `make` | Muestra la lista de comandos |

## Turnos

Las reglas están en `internal/booking/booking.go`:

- Franjas de 30 minutos con lugar para 2 personas. Una reserva puede ser de 1 o de 2 personas.
- Se puede reservar hasta 1 hora antes y como máximo 30 días adelante.
- El horario se arma desde la tabla `shift` (al principio: lunes a viernes de 16 a 19).
- Los días de la tabla `blocked_day` (feriados, vacaciones) no se ofrecen.

Hasta que esté el panel (paso 3), el horario y los días bloqueados se cambian con
`make db-shell`. Por ejemplo, para bloquear un feriado:

```sql
INSERT INTO blocked_day (day, reason) VALUES ('2027-02-15', 'Carnaval');
```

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

1. Copiar `.env.example` a `.env` y completar la clave de la base, `DOMAIN` y,
   mientras se use cal.com, `BOOKING_URL`.
2. Correr `make docker-up`.

Caddy recibe los pedidos en los puertos 80 y 443, saca el certificado HTTPS
y se los pasa a la aplicación. Ni la aplicación ni la base quedan expuestas
directamente a internet.

## Plan

- [x] **Paso 1:** sitio informativo, con la reserva por cal.com
- [x] **Paso 2:** turnos propios con PostgreSQL: franjas de 30 minutos con 2 lugares, horario configurable y reservas simultáneas sin pasarse del cupo
- [ ] **Paso 3:** pago con Mercado Pago (webhook con firma verificada), panel de administración y emails
- [ ] **Paso 4:** ajustes con uso real
