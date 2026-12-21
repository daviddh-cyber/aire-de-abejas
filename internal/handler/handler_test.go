package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"airedeabejas/internal/business"
)

// newTestHandler arma el handler con datos de prueba
func newTestHandler() http.Handler {
	info := business.Default("https://cal.com/prueba")
	info.WhatsAppNumber = "5491100000000"
	info.Email = "hola@ejemplo.com"
	return New(info, nil)
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string // texto que tiene que aparecer en la respuesta ("" para no revisarla)
	}{
		{"pagina principal", http.MethodGet, "/", http.StatusOK, "Aire de Abejas"},
		{"link para reservar", http.MethodGet, "/", http.StatusOK, "https://cal.com/prueba"},
		{"boton de whatsapp", http.MethodGet, "/", http.StatusOK, "https://wa.me/5491100000000"},
		// templ.URL cambia los links que considera peligrosos: esto confirma que deja pasar el mailto
		{"link de email", http.MethodGet, "/", http.StatusOK, "mailto:hola@ejemplo.com"},
		{"boton como llegar", http.MethodGet, "/", http.StatusOK, "https://www.google.com/maps/search/"},
		{"salud", http.MethodGet, "/healthz", http.StatusOK, "ok"},
		{"estilos", http.MethodGet, "/static/css/styles.css", http.StatusOK, ""},
		{"htmx", http.MethodGet, "/static/js/htmx.min.js", http.StatusOK, ""},
		{"ruta que no existe", http.MethodGet, "/no-existe", http.StatusNotFound, ""},
		{"archivo estatico que no existe", http.MethodGet, "/static/css/no-existe.css", http.StatusNotFound, ""},
		{"metodo no permitido", http.MethodPost, "/", http.StatusMethodNotAllowed, ""},
	}

	h := newTestHandler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("codigo = %d, se esperaba %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("la respuesta no contiene %q", tt.wantBody)
			}
		})
	}
}

// sin numero de WhatsApp, el boton no tiene que aparecer
func TestHomeWithoutWhatsApp(t *testing.T) {
	h := New(business.Default("https://cal.com/prueba"), nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if strings.Contains(rec.Body.String(), "wa.me") {
		t.Error("aparece el link de WhatsApp aunque no hay numero cargado")
	}
}
