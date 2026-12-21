package booking

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/mail"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Repository es lo que el servicio necesita de la base
type Repository interface {
	ListShifts(ctx context.Context) ([]Shift, error)
	// ListBlockedDays devuelve los dias bloqueados entre from y to (incluidos), con la clave DateLayout
	ListBlockedDays(ctx context.Context, from, to time.Time) (map[string]bool, error)
	// ListOccupancy devuelve las personas anotadas en cada franja que empieza entre from (incluido)
	// y to (excluido), con el inicio de la franja en segundos Unix como clave
	ListOccupancy(ctx context.Context, from, to time.Time) (map[int64]int, error)
	// Create guarda la reserva solo si con ella la franja no pasa de capacity personas; si no, devuelve ErrSlotFull
	Create(ctx context.Context, reservation Reservation, capacity int) (Reservation, error)
	// GetByCode devuelve la reserva con ese codigo, o ErrNotFound
	GetByCode(ctx context.Context, code string) (Reservation, error)
}

// Service aplica las reglas de los turnos
type Service struct {
	repo    Repository
	now     func() time.Time // reloj reemplazable en los tests
	newCode func() string    // generador de codigos reemplazable en los tests
}

// NewService crea el servicio con el repositorio que va a usar
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now, newCode: rand.Text}
}

// Calendar devuelve los dias que tienen franjas reservables, desde hoy hasta MaxAdvanceDays adelante.
// Las franjas sin lugar tambien aparecen (con Free en 0) para mostrarlas como completas
func (s *Service) Calendar(ctx context.Context) ([]Day, error) {
	now := s.now().In(Location)
	today := startOfDay(now)
	lastDay := today.AddDate(0, 0, MaxAdvanceDays)

	shifts, err := s.repo.ListShifts(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer el horario: %w", err)
	}
	blocked, err := s.repo.ListBlockedDays(ctx, today, lastDay)
	if err != nil {
		return nil, fmt.Errorf("leer los días bloqueados: %w", err)
	}
	occupancy, err := s.repo.ListOccupancy(ctx, today, lastDay.AddDate(0, 0, 1))
	if err != nil {
		return nil, fmt.Errorf("leer la ocupación: %w", err)
	}

	var days []Day
	for date := today; !date.After(lastDay); date = date.AddDate(0, 0, 1) {
		if blocked[date.Format(DateLayout)] {
			continue
		}
		slots := daySlots(date, shifts, now, occupancy)
		if len(slots) > 0 {
			days = append(days, Day{Date: date, Slots: slots})
		}
	}
	return days, nil
}

// daySlots arma las franjas de un dia a partir del horario, sin las que estan a menos de MinNotice
func daySlots(date time.Time, shifts []Shift, now time.Time, occupancy map[int64]int) []Slot {
	slotMinutes := int(SlotLength / time.Minute)
	seen := map[int64]bool{} // por si dos rangos del horario se superponen
	var slots []Slot
	for _, shift := range shifts {
		if shift.Weekday != date.Weekday() {
			continue
		}
		// la ultima franja tiene que terminar antes del cierre: de 16 a 19, la ultima es la de las 18:30
		for minute := shift.StartMinute; minute+slotMinutes <= shift.EndMinute; minute += slotMinutes {
			start := time.Date(date.Year(), date.Month(), date.Day(), 0, minute, 0, 0, Location)
			if start.Sub(now) < MinNotice || seen[start.Unix()] {
				continue
			}
			seen[start.Unix()] = true
			free := max(SlotCapacity-occupancy[start.Unix()], 0)
			slots = append(slots, Slot{Start: start, Free: free})
		}
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].Start.Before(slots[j].Start) })
	return slots
}

// Reserve valida los datos y guarda la reserva si la franja existe y tiene lugar
func (s *Service) Reserve(ctx context.Context, req Request) (Reservation, error) {
	reservation, errs := validate(req)
	if len(errs) > 0 {
		return Reservation{}, errs
	}

	// la franja se busca en el calendario: asi se aplican todas las reglas (horario, dias
	// bloqueados, anticipacion) en un solo lugar
	days, err := s.Calendar(ctx)
	if err != nil {
		return Reservation{}, err
	}
	slot, ok := findSlot(days, req.Start)
	if !ok {
		return Reservation{}, ErrSlotUnavailable
	}
	if !slot.HasRoomFor(reservation.People) {
		return Reservation{}, ErrSlotFull
	}

	reservation.Start = slot.Start
	reservation.Code = s.newCode()
	// el repositorio vuelve a contar los lugares con la franja bloqueada: entre la consulta
	// del calendario y este momento otra persona pudo haber reservado
	return s.repo.Create(ctx, reservation, SlotCapacity)
}

// Reservation devuelve la reserva con ese codigo, o ErrNotFound
func (s *Service) Reservation(ctx context.Context, code string) (Reservation, error) {
	if !validCode(code) {
		return Reservation{}, ErrNotFound
	}
	return s.repo.GetByCode(ctx, code)
}

// FindDay devuelve el dia con esa clave ("2027-01-04")
func FindDay(days []Day, key string) (Day, bool) {
	for _, day := range days {
		if day.Key() == key {
			return day, true
		}
	}
	return Day{}, false
}

func findSlot(days []Day, start time.Time) (Slot, bool) {
	for _, day := range days {
		for _, slot := range day.Slots {
			if slot.Start.Equal(start) {
				return slot, true
			}
		}
	}
	return Slot{}, false
}

// validate revisa los datos de la persona y los devuelve normalizados (sin espacios de mas)
func validate(req Request) (Reservation, ValidationErrors) {
	errs := ValidationErrors{}

	if req.Start.IsZero() {
		errs[FieldSlot] = "Elegí un horario."
	}
	if req.People < 1 || req.People > MaxPeople {
		errs[FieldPeople] = "Elegí 1 o 2 personas."
	}

	name := strings.Join(strings.Fields(req.Name), " ")
	switch length := utf8.RuneCountInString(name); {
	case length < 2:
		errs[FieldName] = "Escribí tu nombre."
	case length > 80:
		errs[FieldName] = "El nombre es demasiado largo."
	}

	phone := strings.Join(strings.Fields(req.Phone), " ")
	if !validPhone(phone) {
		errs[FieldPhone] = "Escribí un teléfono válido, con código de área."
	}

	email := strings.TrimSpace(req.Email)
	if !validEmail(email) {
		errs[FieldEmail] = "Escribí un email válido."
	}

	return Reservation{People: req.People, Name: name, Phone: phone, Email: email}, errs
}

// validPhone acepta numeros, espacios, "+", "-" y parentesis, con entre 8 y 15 digitos
func validPhone(phone string) bool {
	digits := 0
	for _, r := range phone {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case strings.ContainsRune(" +-()", r):
		default:
			return false
		}
	}
	return digits >= 8 && digits <= 15
}

// validEmail acepta una direccion sola (sin nombre adelante) con un dominio que tenga punto
func validEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	return strings.Contains(email[at+1:], ".")
}

// validCode revisa que el codigo tenga la forma de los que genera rand.Text (26 caracteres en base32)
// antes de consultar la base
func validCode(code string) bool {
	if len(code) != 26 {
		return false
	}
	for _, r := range code {
		if !(r >= 'A' && r <= 'Z' || r >= '2' && r <= '7') {
			return false
		}
	}
	return true
}

// startOfDay devuelve las 00:00 de ese dia en hora argentina
func startOfDay(t time.Time) time.Time {
	t = t.In(Location)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, Location)
}
