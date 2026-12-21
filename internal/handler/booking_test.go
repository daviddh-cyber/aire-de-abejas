package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"airedeabejas/internal/booking"
	"airedeabejas/internal/business"
)

// fakeBooking responde lo que cada test le carga y guarda el ultimo pedido de reserva
type fakeBooking struct {
	days        []booking.Day
	reserveErr  error
	calendarErr error
	lastRequest booking.Request
}

const testCode = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func (f *fakeBooking) Calendar(ctx context.Context) ([]booking.Day, error) {
	return f.days, f.calendarErr
}

func (f *fakeBooking) Reserve(ctx context.Context, req booking.Request) (booking.Reservation, error) {
	f.lastRequest = req
	if f.reserveErr != nil {
		return booking.Reservation{}, f.reserveErr
	}
	return booking.Reservation{Code: testCode, Start: req.Start, People: req.People, Name: req.Name, Status: booking.StatusConfirmed}, nil
}

func (f *fakeBooking) Reservation(ctx context.Context, code string) (booking.Reservation, error) {
	if code != testCode {
		return booking.Reservation{}, booking.ErrNotFound
	}
	return booking.Reservation{Code: testCode, Start: monday16, People: 2, Name: "Ana María", Status: booking.StatusConfirmed}, nil
}

// el lunes 4 de enero de 2027 tiene una franja libre y una completa; el martes 5 esta completo
var (
	monday   = time.Date(2027, time.January, 4, 0, 0, 0, 0, booking.Location)
	monday16 = time.Date(2027, time.January, 4, 16, 0, 0, 0, booking.Location)
	tuesday  = time.Date(2027, time.January, 5, 0, 0, 0, 0, booking.Location)
)

func newFakeBooking() *fakeBooking {
	return &fakeBooking{days: []booking.Day{
		{Date: monday, Slots: []booking.Slot{
			{Start: monday16, Free: 2},
			{Start: monday16.Add(30 * time.Minute), Free: 0},
		}},
		{Date: tuesday, Slots: []booking.Slot{
			{Start: tuesday.Add(16 * time.Hour), Free: 0},
		}},
	}}
}

func newBookingHandler(fake *fakeBooking) http.Handler {
	return New(business.Default("/turnos"), fake)
}

func do(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func postForm(values url.Values) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/turnos", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func validForm() url.Values {
	return url.Values{
		"personas": {"1"},
		"fecha":    {"2027-01-04"},
		"horario":  {strconv.FormatInt(monday16.Unix(), 10)},
		"nombre":   {"Ana María"},
		"telefono": {"011 4444-5555"},
		"email":    {"ana@example.com"},
	}
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, texts ...string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("código = %d, se esperaba %d\n%s", rec.Code, status, rec.Body.String())
	}
	for _, text := range texts {
		if !strings.Contains(rec.Body.String(), text) {
			t.Errorf("la respuesta no contiene %q", text)
		}
	}
}

func TestBookingRoutesDisabledWithCalCom(t *testing.T) {
	h := New(business.Default("https://cal.com/prueba"), nil)

	for _, path := range []string{"/turnos", "/turnos/panel", "/turnos/reserva/" + testCode} {
		if rec := do(h, httptest.NewRequest(http.MethodGet, path, nil)); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, se esperaba 404 mientras se usa cal.com", path, rec.Code)
		}
	}
}

func TestHomeLinksToOwnBooking(t *testing.T) {
	rec := do(newBookingHandler(newFakeBooking()), httptest.NewRequest(http.MethodGet, "/", nil))

	assertResponse(t, rec, http.StatusOK, `href="/turnos"`)
}

func TestBookingPage(t *testing.T) {
	rec := do(newBookingHandler(newFakeBooking()), httptest.NewRequest(http.MethodGet, "/turnos", nil))

	// sin dia elegido se muestra el primero con lugar, con sus franjas
	assertResponse(t, rec, http.StatusOK, "Reservá tu turno", `id="reserva"`, "lun 4/1", "mar 5/1", "lunes 4 de enero", "16:00", "completo")
}

func TestBookingPanel(t *testing.T) {
	t.Run("dia elegido", func(t *testing.T) {
		rec := do(newBookingHandler(newFakeBooking()), httptest.NewRequest(http.MethodGet, "/turnos/panel?fecha=2027-01-04&personas=2", nil))

		assertResponse(t, rec, http.StatusOK, "lunes 4 de enero", "Reservar para 2 personas")
		if strings.Contains(rec.Body.String(), "<html") {
			t.Error("el panel tiene que ser un fragmento, no la página completa")
		}
	})

	t.Run("dia completo elige otro", func(t *testing.T) {
		rec := do(newBookingHandler(newFakeBooking()), httptest.NewRequest(http.MethodGet, "/turnos/panel?fecha=2027-01-05", nil))

		assertResponse(t, rec, http.StatusOK, "lunes 4 de enero")
	})

	t.Run("sin turnos", func(t *testing.T) {
		rec := do(newBookingHandler(&fakeBooking{}), httptest.NewRequest(http.MethodGet, "/turnos/panel", nil))

		assertResponse(t, rec, http.StatusOK, "no hay turnos disponibles")
	})

	t.Run("error de la base", func(t *testing.T) {
		fake := newFakeBooking()
		fake.calendarErr = errors.New("la base no responde")

		rec := do(newBookingHandler(fake), httptest.NewRequest(http.MethodGet, "/turnos/panel", nil))

		assertResponse(t, rec, http.StatusInternalServerError)
		if strings.Contains(rec.Body.String(), "la base no responde") {
			t.Error("el error interno no se le tiene que mostrar a la persona")
		}
	})
}

func TestReserve(t *testing.T) {
	t.Run("sale bien", func(t *testing.T) {
		fake := newFakeBooking()

		rec := do(newBookingHandler(fake), postForm(validForm()))

		assertResponse(t, rec, http.StatusOK, "Tu turno quedó reservado", "/turnos/reserva/"+testCode)
		if !fake.lastRequest.Start.Equal(monday16) || fake.lastRequest.People != 1 || fake.lastRequest.Email != "ana@example.com" {
			t.Errorf("pedido que llegó al servicio = %+v", fake.lastRequest)
		}
	})

	t.Run("datos invalidos", func(t *testing.T) {
		fake := newFakeBooking()
		fake.reserveErr = booking.ValidationErrors{booking.FieldName: "Escribí tu nombre."}
		form := validForm()
		form.Set("nombre", "")

		rec := do(newBookingHandler(fake), postForm(form))

		// vuelve el panel con el error y con lo que la persona ya habia escrito
		assertResponse(t, rec, http.StatusUnprocessableEntity, "Escribí tu nombre.", `value="ana@example.com"`)
	})

	t.Run("horario ocupado", func(t *testing.T) {
		fake := newFakeBooking()
		fake.reserveErr = booking.ErrSlotFull

		rec := do(newBookingHandler(fake), postForm(validForm()))

		assertResponse(t, rec, http.StatusConflict, "se acaba de ocupar")
	})

	t.Run("horario no disponible", func(t *testing.T) {
		fake := newFakeBooking()
		fake.reserveErr = booking.ErrSlotUnavailable

		rec := do(newBookingHandler(fake), postForm(validForm()))

		assertResponse(t, rec, http.StatusConflict, "ya no está disponible")
	})

	t.Run("horario que no es un numero", func(t *testing.T) {
		fake := newFakeBooking()
		form := validForm()
		form.Set("horario", "mañana")

		do(newBookingHandler(fake), postForm(form))

		if !fake.lastRequest.Start.IsZero() {
			t.Errorf("Start = %v, se esperaba cero para que lo rechace la validación", fake.lastRequest.Start)
		}
	})

	t.Run("error de la base", func(t *testing.T) {
		fake := newFakeBooking()
		fake.reserveErr = errors.New("la base no responde")

		rec := do(newBookingHandler(fake), postForm(validForm()))

		assertResponse(t, rec, http.StatusInternalServerError)
	})
}

func TestReservationPage(t *testing.T) {
	h := newBookingHandler(newFakeBooking())

	rec := do(h, httptest.NewRequest(http.MethodGet, "/turnos/reserva/"+testCode, nil))
	assertResponse(t, rec, http.StatusOK, "Tu reserva", "lunes 4 de enero", "16:00", "2 personas", "Ana María")

	rec = do(h, httptest.NewRequest(http.MethodGet, "/turnos/reserva/OTRO", nil))
	assertResponse(t, rec, http.StatusNotFound, "No encontramos esa reserva")
}
