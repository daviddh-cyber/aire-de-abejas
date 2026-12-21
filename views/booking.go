package views

import (
	"fmt"
	"strconv"
	"time"

	"airedeabejas/internal/booking"
)

// BookingForm son los datos que escribio la persona y los errores para mostrarle
type BookingForm struct {
	Name    string
	Phone   string
	Email   string
	Slot    int64 // franja elegida (segundos Unix del inicio); 0 si ninguna
	Errors  booking.ValidationErrors
	Message string // error general, por ejemplo si el horario se ocupo
}

// BookingPanelData es lo que muestra el panel de reservas
type BookingPanelData struct {
	Days        []booking.Day
	Selected    booking.Day
	HasSelected bool
	People      int
	Form        BookingForm
}

// peopleOptions son las opciones de "¿Cuántas personas?"
var peopleOptions = []int{1, 2}

var weekdays = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
var shortWeekdays = [...]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}
var months = [...]string{"", "enero", "febrero", "marzo", "abril", "mayo", "junio", "julio",
	"agosto", "septiembre", "octubre", "noviembre", "diciembre"}

// shortDate da "lun 4/1"
func shortDate(t time.Time) string {
	t = t.In(booking.Location)
	return fmt.Sprintf("%s %d/%d", shortWeekdays[t.Weekday()], t.Day(), int(t.Month()))
}

// longDate da "lunes 4 de enero"
func longDate(t time.Time) string {
	t = t.In(booking.Location)
	return fmt.Sprintf("%s %d de %s", weekdays[t.Weekday()], t.Day(), months[t.Month()])
}

// hour da "16:00"
func hour(t time.Time) string {
	return t.In(booking.Location).Format("15:04")
}

// slotValue es el valor del radio de cada franja: el inicio en segundos Unix
func slotValue(slot booking.Slot) string {
	return strconv.FormatInt(slot.Start.Unix(), 10)
}

func freeLabel(free int) string {
	switch free {
	case 0:
		return "completo"
	case 1:
		return "1 lugar"
	default:
		return strconv.Itoa(free) + " lugares"
	}
}

func peopleLabel(people int) string {
	if people == 1 {
		return "1 persona"
	}
	return strconv.Itoa(people) + " personas"
}

func reservationURL(code string) string {
	return "/turnos/reserva/" + code
}
