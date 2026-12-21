// Package config lee la configuracion de la aplicacion desde variables de entorno.
// Los datos que cambian entre la compu y el servidor (puerto, links, la base y mas adelante
// las claves de Mercado Pago) van aca y no en el codigo.
package config

import (
	"errors"
	"net/url"
	"os"
)

// Config tiene la configuracion que necesita la aplicacion para arrancar
type Config struct {
	// Addr es la direccion donde escucha el servidor, por ejemplo ":8080"
	Addr string
	// BookingURL es el link de cal.com. Vacio: se usa el sistema de turnos propio (/turnos)
	BookingURL string
	// DatabaseURL es la conexion a PostgreSQL (postgres://usuario:clave@host:puerto/base?sslmode=disable)
	DatabaseURL string
}

// Load lee la configuracion; si falta algo obligatorio o esta mal escrito, devuelve el error
func Load() (Config, error) {
	cfg := Config{
		Addr:        getEnv("ADDR", ":8080"),
		BookingURL:  os.Getenv("BOOKING_URL"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("falta la variable DATABASE_URL (correr con `make dev`, que la arma desde .env)")
	}
	// se valida aca para que un link mal copiado se note al arrancar y no cuando un cliente toca "Reservar"
	if cfg.BookingURL != "" {
		if u, err := url.Parse(cfg.BookingURL); err != nil || u.Scheme != "https" || u.Host == "" {
			return Config{}, errors.New("BOOKING_URL tiene que ser un link completo que empiece con https:// (o quedar vacío para usar los turnos propios)")
		}
	}

	return cfg, nil
}

// OwnBooking dice si se usa el sistema de turnos propio en vez de cal.com
func (c Config) OwnBooking() bool {
	return c.BookingURL == ""
}

// getEnv devuelve la variable de entorno o el valor por defecto si no esta definida
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
