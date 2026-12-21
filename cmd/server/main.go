package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	// incluye las zonas horarias en el binario: los turnos se manejan en hora argentina
	_ "time/tzdata"

	"airedeabejas/internal/business"
	"airedeabejas/internal/config"
	"airedeabejas/internal/handler"
	"airedeabejas/internal/middleware"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run devuelve el error en vez de llamar a log.Fatal, asi se ejecutan los defer
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	info := business.Default(cfg.BookingURL)

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: middleware.Logging(handler.New(info)),
		// limites de tiempo: la pagina va a estar expuesta a internet y sin ellos
		// una conexion lenta o malintencionada puede quedar abierta para siempre
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// el contexto se cancela con Ctrl+C (SIGINT) o con SIGTERM (lo que manda Docker al frenar el contenedor)
	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// el servidor atiende en otra gorutina; si no puede arrancar, el error llega por el canal
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Servidor escuchando en %s", cfg.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	// espera lo primero que pase: que el servidor falle o que se corte con Ctrl+C
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-signalContext.Done():
	}

	// deja de aceptar pedidos nuevos y espera hasta 10 segundos a que terminen los que estan en curso
	log.Println("Apagando el servidor...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
