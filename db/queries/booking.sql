-- name: ListShifts :many
SELECT * FROM shift ORDER BY weekday, start_minute;

-- name: ListBlockedDays :many
-- dias bloqueados dentro del rango (los dos extremos incluidos)
SELECT day FROM blocked_day
WHERE day BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date
ORDER BY day;

-- name: ListOccupancy :many
-- personas anotadas en cada franja del rango; las franjas sin reservas no aparecen
SELECT slot_start, SUM(people)::integer AS people
FROM reservation
WHERE status = 'confirmed'
  AND slot_start >= sqlc.arg(from_time)
  AND slot_start < sqlc.arg(to_time)
GROUP BY slot_start;

-- name: LockSlot :exec
-- bloquea la franja hasta que termine la transaccion: si dos personas reservan la misma franja
-- al mismo tiempo, la segunda espera a que la primera termine y despues cuenta los lugares
SELECT pg_advisory_xact_lock(sqlc.arg(slot_key)::bigint);

-- name: CountPeopleInSlot :one
SELECT COALESCE(SUM(people), 0)::integer AS people
FROM reservation
WHERE status = 'confirmed' AND slot_start = sqlc.arg(slot_start);

-- name: CreateReservation :one
INSERT INTO reservation (code, slot_start, people, name, phone, email)
VALUES (sqlc.arg(code), sqlc.arg(slot_start), sqlc.arg(people), sqlc.arg(name), sqlc.arg(phone), sqlc.arg(email))
RETURNING *;

-- name: GetReservationByCode :one
SELECT * FROM reservation WHERE code = sqlc.arg(code);
