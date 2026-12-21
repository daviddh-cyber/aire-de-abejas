package booking

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// fakeRepo guarda todo en memoria: los tests no necesitan la base ni Docker
type fakeRepo struct {
	shifts       []Shift
	blocked      map[string]bool
	reservations []Reservation
	// fullOnCreate simula que otra persona ocupo la franja entre el calendario y el guardado
	fullOnCreate bool
}

// newFakeRepo arranca con el horario real: lunes a viernes de 16 a 19
func newFakeRepo() *fakeRepo {
	repo := &fakeRepo{blocked: map[string]bool{}}
	for day := time.Monday; day <= time.Friday; day++ {
		repo.shifts = append(repo.shifts, Shift{Weekday: day, StartMinute: 16 * 60, EndMinute: 19 * 60})
	}
	return repo
}

func (r *fakeRepo) ListShifts(ctx context.Context) ([]Shift, error) {
	return r.shifts, nil
}

func (r *fakeRepo) ListBlockedDays(ctx context.Context, from, to time.Time) (map[string]bool, error) {
	return r.blocked, nil
}

func (r *fakeRepo) ListOccupancy(ctx context.Context, from, to time.Time) (map[int64]int, error) {
	occupancy := map[int64]int{}
	for _, res := range r.reservations {
		if !res.Start.Before(from) && res.Start.Before(to) {
			occupancy[res.Start.Unix()] += res.People
		}
	}
	return occupancy, nil
}

func (r *fakeRepo) Create(ctx context.Context, res Reservation, capacity int) (Reservation, error) {
	if r.fullOnCreate {
		return Reservation{}, ErrSlotFull
	}
	taken := 0
	for _, other := range r.reservations {
		if other.Start.Equal(res.Start) {
			taken += other.People
		}
	}
	if taken+res.People > capacity {
		return Reservation{}, ErrSlotFull
	}
	res.ID = int64(len(r.reservations) + 1)
	res.Status = StatusConfirmed
	r.reservations = append(r.reservations, res)
	return res, nil
}

func (r *fakeRepo) GetByCode(ctx context.Context, code string) (Reservation, error) {
	for _, res := range r.reservations {
		if res.Code == code {
			return res, nil
		}
	}
	return Reservation{}, ErrNotFound
}

// at arma una hora argentina; el 4 de enero de 2027 es lunes
func at(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, Location)
}

// newTestService crea el servicio con el reloj fijo en now
func newTestService(repo *fakeRepo, now time.Time) *Service {
	s := NewService(repo)
	s.now = func() time.Time { return now }
	s.newCode = func() string { return "ABCDEFGHIJKLMNOPQRSTUVWXYZ" }
	return s
}

func slotTimes(day Day) []string {
	var times []string
	for _, slot := range day.Slots {
		times = append(times, slot.Start.Format("15:04"))
	}
	return times
}

func mustCalendar(t *testing.T, s *Service) []Day {
	t.Helper()
	days, err := s.Calendar(context.Background())
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	return days
}

func mustDay(t *testing.T, days []Day, key string) Day {
	t.Helper()
	day, ok := FindDay(days, key)
	if !ok {
		t.Fatalf("no aparece el día %s", key)
	}
	return day
}

func TestCalendarSlotsOfADay(t *testing.T) {
	// domingo a la mañana: el primer dia con turnos es el lunes
	s := newTestService(newFakeRepo(), at(2027, time.January, 3, 10, 0))

	days := mustCalendar(t, s)

	if days[0].Key() != "2027-01-04" {
		t.Fatalf("primer día = %s, se esperaba el lunes 2027-01-04", days[0].Key())
	}
	got := strings.Join(slotTimes(days[0]), " ")
	if want := "16:00 16:30 17:00 17:30 18:00 18:30"; got != want {
		t.Errorf("franjas = %s, se esperaba %s", got, want)
	}
	for _, slot := range days[0].Slots {
		if slot.Free != SlotCapacity {
			t.Errorf("la franja de las %s tiene %d lugares, se esperaban %d", slot.Start.Format("15:04"), slot.Free, SlotCapacity)
		}
	}
}

func TestCalendarSkipsWeekends(t *testing.T) {
	s := newTestService(newFakeRepo(), at(2027, time.January, 3, 10, 0))

	for _, day := range mustCalendar(t, s) {
		if wd := day.Date.Weekday(); wd == time.Saturday || wd == time.Sunday {
			t.Errorf("aparece %s (%s), que no tiene horario", day.Key(), wd)
		}
	}
}

func TestCalendarMinNotice(t *testing.T) {
	tests := []struct {
		name  string
		now   time.Time
		first string // primera franja del lunes
	}{
		{"a las 15:10 el primero es 16:30", at(2027, time.January, 4, 15, 10), "16:30"},
		{"justo una hora antes se puede", at(2027, time.January, 4, 15, 0), "16:00"},
		{"a las 15:01 ya no se puede el de las 16", at(2027, time.January, 4, 15, 1), "16:30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestService(newFakeRepo(), tt.now)

			day := mustDay(t, mustCalendar(t, s), "2027-01-04")

			if got := day.Slots[0].Start.Format("15:04"); got != tt.first {
				t.Errorf("primera franja = %s, se esperaba %s", got, tt.first)
			}
		})
	}
}

func TestCalendarTodayAfterClosing(t *testing.T) {
	// lunes 18:00: la de las 18:30 esta a menos de una hora, asi que el lunes no aparece
	s := newTestService(newFakeRepo(), at(2027, time.January, 4, 18, 0))

	if _, ok := FindDay(mustCalendar(t, s), "2027-01-04"); ok {
		t.Error("aparece el lunes aunque ya no le quedan franjas reservables")
	}
}

func TestCalendarMaxAdvance(t *testing.T) {
	// desde el lunes 4 de enero, 30 dias adelante es el miercoles 3 de febrero
	s := newTestService(newFakeRepo(), at(2027, time.January, 4, 10, 0))

	days := mustCalendar(t, s)

	if last := days[len(days)-1].Key(); last != "2027-02-03" {
		t.Errorf("último día = %s, se esperaba 2027-02-03", last)
	}
}

func TestCalendarBlockedDay(t *testing.T) {
	repo := newFakeRepo()
	repo.blocked["2027-01-05"] = true
	s := newTestService(repo, at(2027, time.January, 3, 10, 0))

	if _, ok := FindDay(mustCalendar(t, s), "2027-01-05"); ok {
		t.Error("aparece un día bloqueado")
	}
}

func TestCalendarOccupancy(t *testing.T) {
	repo := newFakeRepo()
	repo.reservations = []Reservation{
		{Start: at(2027, time.January, 4, 16, 0), People: 1},
		{Start: at(2027, time.January, 4, 16, 30), People: 2},
	}
	s := newTestService(repo, at(2027, time.January, 3, 10, 0))

	day := mustDay(t, mustCalendar(t, s), "2027-01-04")

	if day.Slots[0].Free != 1 || day.Slots[0].HasRoomFor(2) {
		t.Errorf("16:00 con una persona: libres = %d, se esperaba 1 y que no entren 2", day.Slots[0].Free)
	}
	if day.Slots[1].Free != 0 || day.Slots[1].HasRoomFor(1) {
		t.Errorf("16:30 completa: libres = %d, se esperaba 0", day.Slots[1].Free)
	}
	if !day.HasRoomFor(2) {
		t.Error("el día tiene franjas vacías, tendrían que entrar 2 personas")
	}
}

func TestCalendarMorningShift(t *testing.T) {
	// el horario es configurable: sumar la mañana de 9 a 12 es agregar un rango
	repo := newFakeRepo()
	repo.shifts = append(repo.shifts, Shift{Weekday: time.Monday, StartMinute: 9 * 60, EndMinute: 12 * 60})
	s := newTestService(repo, at(2027, time.January, 3, 10, 0))

	day := mustDay(t, mustCalendar(t, s), "2027-01-04")

	got := strings.Join(slotTimes(day), " ")
	want := "09:00 09:30 10:00 10:30 11:00 11:30 16:00 16:30 17:00 17:30 18:00 18:30"
	if got != want {
		t.Errorf("franjas = %s, se esperaba %s", got, want)
	}
}

// validRequest es una reserva correcta para el lunes 4 a las 16:00
func validRequest() Request {
	return Request{
		Start:  at(2027, time.January, 4, 16, 0),
		People: 1,
		Name:   "  Ana   María  ",
		Phone:  "011 4444-5555",
		Email:  " ana@example.com ",
	}
}

func TestReserveOK(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, at(2027, time.January, 3, 10, 0))

	res, err := s.Reserve(context.Background(), validRequest())

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if res.Code != "ABCDEFGHIJKLMNOPQRSTUVWXYZ" || res.Status != StatusConfirmed {
		t.Errorf("reserva = %+v", res)
	}
	if res.Name != "Ana María" || res.Email != "ana@example.com" {
		t.Errorf("no se normalizaron los datos: nombre %q, email %q", res.Name, res.Email)
	}
	if len(repo.reservations) != 1 {
		t.Errorf("hay %d reservas guardadas, se esperaba 1", len(repo.reservations))
	}
}

func TestReserveValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Request)
		field  string
	}{
		{"sin horario", func(r *Request) { r.Start = time.Time{} }, FieldSlot},
		{"cero personas", func(r *Request) { r.People = 0 }, FieldPeople},
		{"tres personas", func(r *Request) { r.People = 3 }, FieldPeople},
		{"sin nombre", func(r *Request) { r.Name = "   " }, FieldName},
		{"nombre muy largo", func(r *Request) { r.Name = strings.Repeat("a", 81) }, FieldName},
		{"teléfono corto", func(r *Request) { r.Phone = "1234" }, FieldPhone},
		{"teléfono con letras", func(r *Request) { r.Phone = "011 4444 abcd" }, FieldPhone},
		{"email sin arroba", func(r *Request) { r.Email = "ana.example.com" }, FieldEmail},
		{"email sin punto en el dominio", func(r *Request) { r.Email = "ana@example" }, FieldEmail},
		{"email con nombre adelante", func(r *Request) { r.Email = "Ana <ana@example.com>" }, FieldEmail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepo()
			s := newTestService(repo, at(2027, time.January, 3, 10, 0))
			req := validRequest()
			tt.change(&req)

			_, err := s.Reserve(context.Background(), req)

			var errs ValidationErrors
			if !errors.As(err, &errs) {
				t.Fatalf("error = %v, se esperaba un error de validación", err)
			}
			if _, ok := errs[tt.field]; !ok || len(errs) != 1 {
				t.Errorf("errores = %v, se esperaba solo el del campo %q", errs, tt.field)
			}
			if len(repo.reservations) != 0 {
				t.Error("se guardó una reserva con datos inválidos")
			}
		})
	}
}

func TestReserveReportsAllErrorsAtOnce(t *testing.T) {
	s := newTestService(newFakeRepo(), at(2027, time.January, 3, 10, 0))

	_, err := s.Reserve(context.Background(), Request{})

	var errs ValidationErrors
	if !errors.As(err, &errs) || len(errs) != 5 {
		t.Errorf("errores = %v, se esperaban los 5 campos", err)
	}
}

func TestReserveUnavailableSlot(t *testing.T) {
	tests := []struct {
		name  string
		start time.Time
	}{
		{"no coincide con una franja", at(2027, time.January, 4, 16, 15)},
		{"fuera del horario", at(2027, time.January, 4, 20, 0)},
		{"sábado", at(2027, time.January, 9, 16, 0)},
		{"más de 30 días adelante", at(2027, time.February, 4, 16, 0)},
		{"ya pasó", at(2026, time.December, 28, 16, 0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestService(newFakeRepo(), at(2027, time.January, 3, 10, 0))
			req := validRequest()
			req.Start = tt.start

			_, err := s.Reserve(context.Background(), req)

			if !errors.Is(err, ErrSlotUnavailable) {
				t.Errorf("error = %v, se esperaba ErrSlotUnavailable", err)
			}
		})
	}
}

func TestReserveFull(t *testing.T) {
	t.Run("dos personas con un solo lugar libre", func(t *testing.T) {
		repo := newFakeRepo()
		repo.reservations = []Reservation{{Start: at(2027, time.January, 4, 16, 0), People: 1}}
		s := newTestService(repo, at(2027, time.January, 3, 10, 0))
		req := validRequest()
		req.People = 2

		_, err := s.Reserve(context.Background(), req)

		if !errors.Is(err, ErrSlotFull) {
			t.Errorf("error = %v, se esperaba ErrSlotFull", err)
		}
	})

	t.Run("otra persona reserva mientras tanto", func(t *testing.T) {
		repo := newFakeRepo()
		repo.fullOnCreate = true
		s := newTestService(repo, at(2027, time.January, 3, 10, 0))

		_, err := s.Reserve(context.Background(), validRequest())

		if !errors.Is(err, ErrSlotFull) {
			t.Errorf("error = %v, se esperaba ErrSlotFull", err)
		}
	})

	t.Run("dos reservas de una persona llenan la franja", func(t *testing.T) {
		repo := newFakeRepo()
		s := newTestService(repo, at(2027, time.January, 3, 10, 0))
		ctx := context.Background()

		for i := range 2 {
			if _, err := s.Reserve(ctx, validRequest()); err != nil {
				t.Fatalf("reserva %d: %v", i+1, err)
			}
		}
		_, err := s.Reserve(ctx, validRequest())

		if !errors.Is(err, ErrSlotFull) {
			t.Errorf("tercera reserva: error = %v, se esperaba ErrSlotFull", err)
		}
	})
}

func TestReservationByCode(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, at(2027, time.January, 3, 10, 0))
	created, err := s.Reserve(context.Background(), validRequest())
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.Reservation(context.Background(), created.Code)
	if err != nil || got.Code != created.Code {
		t.Errorf("Reservation(%q) = %+v, %v", created.Code, got, err)
	}

	for _, code := range []string{"ZZZZZZZZZZZZZZZZZZZZZZZZZZ", "corto", "abcdefghijklmnopqrstuvwxyz"} {
		if _, err := s.Reservation(context.Background(), code); !errors.Is(err, ErrNotFound) {
			t.Errorf("Reservation(%q): error = %v, se esperaba ErrNotFound", code, err)
		}
	}
}

func TestNewCodeIsValid(t *testing.T) {
	// los codigos reales tienen que pasar la validacion de Reservation
	s := NewService(newFakeRepo())
	for range 100 {
		if code := s.newCode(); !validCode(code) {
			t.Fatalf("el código %q no pasa validCode", code)
		}
	}
}
