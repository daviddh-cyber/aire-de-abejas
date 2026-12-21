// Package repository implementa con PostgreSQL (consultas de sqlc) las interfaces que piden los servicios
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"airedeabejas/db/sqlc"
	"airedeabejas/internal/booking"
)

// BookingRepository implementa booking.Repository
type BookingRepository struct {
	db      *sql.DB // hace falta para abrir transacciones
	queries *sqlc.Queries
}

// NewBookingRepository crea el repositorio sobre la conexion a la base
func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db, queries: sqlc.New(db)}
}

// ListShifts devuelve el horario de atencion
func (r *BookingRepository) ListShifts(ctx context.Context) ([]booking.Shift, error) {
	rows, err := r.queries.ListShifts(ctx)
	if err != nil {
		return nil, err
	}
	shifts := make([]booking.Shift, 0, len(rows))
	for _, row := range rows {
		shifts = append(shifts, booking.Shift{
			Weekday:     time.Weekday(row.Weekday),
			StartMinute: int(row.StartMinute),
			EndMinute:   int(row.EndMinute),
		})
	}
	return shifts, nil
}

// ListBlockedDays devuelve los dias bloqueados entre from y to, incluidos
func (r *BookingRepository) ListBlockedDays(ctx context.Context, from, to time.Time) (map[string]bool, error) {
	rows, err := r.queries.ListBlockedDays(ctx, sqlc.ListBlockedDaysParams{
		FromDay: dateOnly(from),
		ToDay:   dateOnly(to),
	})
	if err != nil {
		return nil, err
	}
	blocked := make(map[string]bool, len(rows))
	for _, day := range rows {
		// la base devuelve la fecha a las 00:00 UTC: se usan el año, el mes y el dia tal cual
		blocked[day.UTC().Format(booking.DateLayout)] = true
	}
	return blocked, nil
}

// ListOccupancy devuelve las personas anotadas por franja
func (r *BookingRepository) ListOccupancy(ctx context.Context, from, to time.Time) (map[int64]int, error) {
	rows, err := r.queries.ListOccupancy(ctx, sqlc.ListOccupancyParams{FromTime: from, ToTime: to})
	if err != nil {
		return nil, err
	}
	occupancy := make(map[int64]int, len(rows))
	for _, row := range rows {
		occupancy[row.SlotStart.Unix()] = int(row.People)
	}
	return occupancy, nil
}

// Create guarda la reserva dentro de una transaccion que bloquea la franja:
// asi dos reservas simultaneas de la misma franja se cuentan una despues de la otra
// y nunca se pasa del cupo
func (r *BookingRepository) Create(ctx context.Context, res booking.Reservation, capacity int) (booking.Reservation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Reservation{}, err
	}
	defer tx.Rollback()
	q := r.queries.WithTx(tx)

	// la clave del bloqueo es el inicio de la franja en segundos: cada franja tiene la suya
	if err := q.LockSlot(ctx, res.Start.Unix()); err != nil {
		return booking.Reservation{}, fmt.Errorf("bloquear la franja: %w", err)
	}
	taken, err := q.CountPeopleInSlot(ctx, res.Start)
	if err != nil {
		return booking.Reservation{}, fmt.Errorf("contar lugares: %w", err)
	}
	if int(taken)+res.People > capacity {
		return booking.Reservation{}, booking.ErrSlotFull
	}

	row, err := q.CreateReservation(ctx, sqlc.CreateReservationParams{
		Code:      res.Code,
		SlotStart: res.Start,
		People:    int16(res.People),
		Name:      res.Name,
		Phone:     res.Phone,
		Email:     res.Email,
	})
	if err != nil {
		return booking.Reservation{}, fmt.Errorf("guardar la reserva: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return booking.Reservation{}, err
	}
	return toReservation(row), nil
}

// GetByCode devuelve la reserva con ese codigo, o booking.ErrNotFound
func (r *BookingRepository) GetByCode(ctx context.Context, code string) (booking.Reservation, error) {
	row, err := r.queries.GetReservationByCode(ctx, code)
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Reservation{}, booking.ErrNotFound
	}
	if err != nil {
		return booking.Reservation{}, err
	}
	return toReservation(row), nil
}

func toReservation(row sqlc.Reservation) booking.Reservation {
	return booking.Reservation{
		ID:        row.ID,
		Code:      row.Code,
		Start:     row.SlotStart.In(booking.Location),
		People:    int(row.People),
		Name:      row.Name,
		Phone:     row.Phone,
		Email:     row.Email,
		Status:    row.Status,
		CreatedAt: row.CreatedAt.In(booking.Location),
	}
}

// dateOnly arma la fecha a las 00:00 UTC con el año, el mes y el dia de t en hora argentina:
// asi la base recibe el dia correcto sin importar como convierta la zona horaria
func dateOnly(t time.Time) time.Time {
	t = t.In(booking.Location)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
