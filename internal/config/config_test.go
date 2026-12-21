package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name       string
		addr       string
		bookingURL string
		wantErr    bool
		wantAddr   string
	}{
		{"todo bien", ":9000", "https://cal.com/aire-de-abejas", false, ":9000"},
		{"puerto por defecto", "", "https://cal.com/aire-de-abejas", false, ":8080"},
		{"falta el link", ":8080", "", true, ""},
		{"link sin https", ":8080", "http://cal.com/aire-de-abejas", true, ""},
		{"link incompleto", ":8080", "cal.com/aire-de-abejas", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv deja las variables como estaban al terminar cada prueba
			t.Setenv("ADDR", tt.addr)
			t.Setenv("BOOKING_URL", tt.bookingURL)

			cfg, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Fatal("se esperaba un error y no hubo")
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if cfg.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, se esperaba %q", cfg.Addr, tt.wantAddr)
			}
		})
	}
}
