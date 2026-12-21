package handler

import (
	"log"
	"net/http"

	"github.com/a-h/templ"

	"airedeabejas/internal/business"
	"airedeabejas/static"
	"airedeabejas/views"
)

// Handler atiende las paginas del sitio
type Handler struct {
	info    business.Info
	booking BookingService
}

// New arma las rutas del sitio.
// Usa los patrones de http.ServeMux (Go 1.22+): el metodo va en la ruta y Go responde
// 405 si llega otro metodo y 404 si la ruta no existe.
// Con bookingService en nil (se sigue usando cal.com) las rutas de /turnos no existen
func New(info business.Info, bookingService BookingService) http.Handler {
	h := &Handler{info: info, booking: bookingService}
	mux := http.NewServeMux()

	// {$} hace que coincida solo "/" y no cualquier ruta que empiece con "/"
	mux.HandleFunc("GET /{$}", h.home)
	// lo usan Docker o el monitoreo para saber si la aplicacion esta viva
	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static.FS)))

	if bookingService != nil {
		mux.HandleFunc("GET /turnos", h.bookingPage)
		mux.HandleFunc("GET /turnos/panel", h.bookingPanel)
		mux.HandleFunc("POST /turnos", h.reserve)
		mux.HandleFunc("GET /turnos/reserva/{code}", h.reservation)
	}

	return mux
}

// home responde la pagina principal
func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, r, http.StatusOK, views.Home(h.info))
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}

// writeHTML responde HTML con ese codigo de estado
func writeHTML(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	// las cabeceras y el codigo van antes del cuerpo
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := component.Render(r.Context(), w); err != nil {
		// el codigo ya se envio, asi que solo queda registrarlo
		log.Printf("error al escribir el html: %s", err)
	}
}
