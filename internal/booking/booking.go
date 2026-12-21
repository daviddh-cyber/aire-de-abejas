// Package booking tiene las reglas de los turnos: que franjas hay, cuantos lugares quedan
// y que datos hacen falta para reservar. No sabe nada de HTTP ni de SQL: la base
// llega a traves de la interfaz Repository, asi los tests usan un repositorio falso.
package booking

import (
	"errors"
	"time"
	// incluye las zonas horarias en el binario: las franjas se arman en hora argentina
	// aunque el servidor (o el contenedor) no tenga la base de zonas horarias instalada
	_ "time/tzdata"
)

// Reglas del negocio (ver el documento de decisiones del proyecto)
const (
	// SlotLength es lo que dura cada sesion
	SlotLength = 30 * time.Minute
	// SlotCapacity es la cantidad de personas por franja
	SlotCapacity = 2
	// MinNotice es la anticipacion minima: a las 15:10 el primer turno posible es el de las 16:30
	MinNotice = time.Hour
	// MaxAdvanceDays es hasta cuantos dias adelante se puede reservar
	MaxAdvanceDays = 30
	// MaxPeople es el maximo de personas en una misma reserva (una pareja ocupa los 2 lugares)
	MaxPeople = 2
)

// DateLayout es el formato de las fechas en los links y formularios ("2027-01-04")
const DateLayout = "2006-01-02"

// Location es la zona horaria del emprendimiento
var Location = mustLoadLocation("America/Argentina/Buenos_Aires")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic("no se pudo cargar la zona horaria " + name + ": " + err.Error())
	}
	return loc
}

// Shift es un rango de atencion de un dia de la semana, en minutos desde las 00:00 (960 = 16:00)
type Shift struct {
	Weekday     time.Weekday
	StartMinute int
	EndMinute   int
}

// Slot es una franja reservable
type Slot struct {
	Start time.Time // en hora argentina
	Free  int       // lugares libres
}

// HasRoomFor dice si entran esas personas en la franja
func (s Slot) HasRoomFor(people int) bool {
	return s.Free >= people
}

// Day es un dia con atencion y sus franjas, ordenadas por hora
type Day struct {
	Date  time.Time // 00:00 del dia, en hora argentina
	Slots []Slot
}

// HasRoomFor dice si en alguna franja del dia entran esas personas
func (d Day) HasRoomFor(people int) bool {
	for _, slot := range d.Slots {
		if slot.HasRoomFor(people) {
			return true
		}
	}
	return false
}

// Key es la fecha en el formato de los links ("2027-01-04")
func (d Day) Key() string {
	return d.Date.Format(DateLayout)
}

// StatusConfirmed es el estado de una reserva vigente (en el paso 3 se suma "pendiente de pago")
const StatusConfirmed = "confirmed"

// Reservation es una reserva guardada
type Reservation struct {
	ID        int64
	Code      string // codigo al azar del link de la reserva
	Start     time.Time
	People    int
	Name      string
	Phone     string
	Email     string
	Status    string
	CreatedAt time.Time
}

// Request son los datos que manda la persona al reservar
type Request struct {
	Start  time.Time // inicio de la franja elegida; cero si no eligio ninguna
	People int
	Name   string
	Phone  string
	Email  string
}

var (
	// ErrSlotUnavailable: la franja no existe, ya paso, esta muy cerca o muy lejos, o el dia esta bloqueado
	ErrSlotUnavailable = errors.New("ese horario no está disponible")
	// ErrSlotFull: la franja existe pero no quedan lugares para esa cantidad de personas
	ErrSlotFull = errors.New("ese horario se acaba de ocupar")
	// ErrNotFound: no hay ninguna reserva con ese codigo
	ErrNotFound = errors.New("no existe esa reserva")
)

// Nombres de los campos del formulario, para asociar cada error a su campo
const (
	FieldPeople = "personas"
	FieldSlot   = "horario"
	FieldName   = "nombre"
	FieldPhone  = "telefono"
	FieldEmail  = "email"
)

// ValidationErrors tiene un mensaje por cada campo con problemas, para mostrarlos todos juntos
type ValidationErrors map[string]string

func (e ValidationErrors) Error() string {
	return "los datos de la reserva no son válidos"
}
