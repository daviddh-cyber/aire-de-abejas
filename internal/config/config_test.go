package config

import "testing"

func TestLoad(t *testing.T) {
	const db = "postgres://abejas:abejas@localhost:5433/abejas?sslmode=disable"
	tests := []struct {
		name        string
		addr        string
		bookingURL  string
		databaseURL string
		wantErr     bool
		wantAddr    string
		wantOwn     bool
	}{
		{"con cal.com", ":9000", "https://cal.com/aire-de-abejas", db, false, ":9000", false},
		{"turnos propios", "", "", db, false, ":8080", true},
		{"falta la base", ":8080", "", "", true, "", false},
		{"link sin https", ":8080", "http://cal.com/aire-de-abejas", db, true, "", false},
		{"link incompleto", ":8080", "cal.com/aire-de-abejas", db, true, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv deja las variables como estaban al terminar cada prueba
			t.Setenv("ADDR", tt.addr)
			t.Setenv("BOOKING_URL", tt.bookingURL)
			t.Setenv("DATABASE_URL", tt.databaseURL)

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
			if cfg.OwnBooking() != tt.wantOwn {
				t.Errorf("OwnBooking() = %v, se esperaba %v", cfg.OwnBooking(), tt.wantOwn)
			}
		})
	}
}
