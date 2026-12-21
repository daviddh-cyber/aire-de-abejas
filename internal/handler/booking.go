package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"airedeabejas/internal/booking"
	"airedeabejas/views"
)

// BookingService es lo que las paginas de turnos necesitan del servicio (los tests usan uno falso)
type BookingService interface {
	Calendar(ctx context.Context) ([]booking.Day, error)
	Reserve(ctx context.Context, req booking.Request) (booking.Reservation, error)
	Reservation(ctx context.Context, code string) (booking.Reservation, error)
}

// bookingPage responde la pagina completa de reservas.
// Acepta ?fecha=2027-01-04&personas=2 para que funcione tambien sin JavaScript
func (h *Handler) bookingPage(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	panel, err := h.buildPanel(r.Context(), query.Get("fecha"), parsePeople(query.Get("personas")), views.BookingForm{})
	if err != nil {
		serverError(w, err)
		return
	}
	writeHTML(w, r, http.StatusOK, views.BookingPage(h.info, panel))
}

// bookingPanel responde solo el panel: HTMX lo pide cada vez que cambian las personas o el dia
func (h *Handler) bookingPanel(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	panel, err := h.buildPanel(r.Context(), query.Get("fecha"), parsePeople(query.Get("personas")), views.BookingForm{})
	if err != nil {
		serverError(w, err)
		return
	}
	writeHTML(w, r, http.StatusOK, views.BookingPanel(panel))
}

// reserve recibe el formulario. Si sale bien responde la confirmacion; si no, el panel con los errores:
// 422 si faltan datos o estan mal, 409 si el horario se ocupo o ya no esta disponible
func (h *Handler) reserve(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulario inválido", http.StatusBadRequest)
		return
	}

	// un valor que no es numero queda en 0 y lo rechaza la validacion del servicio
	people, _ := strconv.Atoi(r.PostFormValue("personas"))
	start := parseSlot(r.PostFormValue("horario"))
	form := views.BookingForm{
		Name:  r.PostFormValue("nombre"),
		Phone: r.PostFormValue("telefono"),
		Email: r.PostFormValue("email"),
	}
	if !start.IsZero() {
		form.Slot = start.Unix()
	}

	res, err := h.booking.Reserve(r.Context(), booking.Request{
		Start:  start,
		People: people,
		Name:   form.Name,
		Phone:  form.Phone,
		Email:  form.Email,
	})

	var status int
	var validationErrors booking.ValidationErrors
	switch {
	case err == nil:
		writeHTML(w, r, http.StatusOK, views.BookingDone(res))
		return
	case errors.As(err, &validationErrors):
		status = http.StatusUnprocessableEntity
		form.Errors = validationErrors
	case errors.Is(err, booking.ErrSlotFull):
		status = http.StatusConflict
		form.Message = "Ese horario se acaba de ocupar. Elegí otro, por favor."
		form.Slot = 0
	case errors.Is(err, booking.ErrSlotUnavailable):
		status = http.StatusConflict
		form.Message = "Ese horario ya no está disponible. Elegí otro, por favor."
		form.Slot = 0
	default:
		serverError(w, err)
		return
	}

	// se vuelve a armar el panel con la ocupacion actual y los datos que escribio la persona
	panel, err := h.buildPanel(r.Context(), r.PostFormValue("fecha"), parsePeople(r.PostFormValue("personas")), form)
	if err != nil {
		serverError(w, err)
		return
	}
	writeHTML(w, r, status, views.BookingPanel(panel))
}

// reservation responde la pagina de una reserva (el link que se guarda la persona)
func (h *Handler) reservation(w http.ResponseWriter, r *http.Request) {
	res, err := h.booking.Reservation(r.Context(), r.PathValue("code"))
	if errors.Is(err, booking.ErrNotFound) {
		writeHTML(w, r, http.StatusNotFound, views.ReservationNotFound(h.info))
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeHTML(w, r, http.StatusOK, views.ReservationPage(h.info, res))
}

// buildPanel arma lo que muestra el panel: los dias, el dia elegido con sus franjas y el formulario
func (h *Handler) buildPanel(ctx context.Context, dateKey string, people int, form views.BookingForm) (views.BookingPanelData, error) {
	days, err := h.booking.Calendar(ctx)
	if err != nil {
		return views.BookingPanelData{}, err
	}
	panel := views.BookingPanelData{Days: days, People: people, Form: form}

	day, ok := booking.FindDay(days, dateKey)
	if !ok || !day.HasRoomFor(people) {
		// sin dia elegido (o si el elegido ya no tiene lugar) se muestra el primero que tenga lugar
		day, ok = firstDayWithRoom(days, people)
	}
	panel.Selected, panel.HasSelected = day, ok
	return panel, nil
}

func firstDayWithRoom(days []booking.Day, people int) (booking.Day, bool) {
	for _, day := range days {
		if day.HasRoomFor(people) {
			return day, true
		}
	}
	return booking.Day{}, false
}

// parsePeople lee la cantidad de personas para mostrar el panel: cualquier cosa que no sea "2" es 1
func parsePeople(value string) int {
	if value == "2" {
		return 2
	}
	return 1
}

// parseSlot lee el horario elegido (inicio de la franja en segundos Unix); si no hay o es invalido, devuelve cero
func parseSlot(value string) time.Time {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds <= 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).In(booking.Location)
}

// serverError registra el error y responde 500 sin mostrar detalles internos
func serverError(w http.ResponseWriter, err error) {
	log.Printf("error interno: %v", err)
	http.Error(w, "Hubo un problema. Probá de nuevo en un rato.", http.StatusInternalServerError)
}
