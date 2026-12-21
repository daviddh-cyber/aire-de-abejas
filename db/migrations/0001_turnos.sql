-- Tablas del sistema de turnos.
-- Las migraciones se aplican solas al arrancar la aplicacion, en orden por nombre, y una sola vez cada una
-- (quedan anotadas en schema_migrations). Una migracion ya aplicada no se edita: los cambios van en una nueva.

-- franjas de atencion por dia de la semana: el horario se cambia aca (y en el paso 3, desde el panel), no en el codigo
CREATE TABLE shift (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- 0 = domingo ... 6 = sabado, igual que time.Weekday de Go
    weekday smallint NOT NULL CONSTRAINT shift_weekday_check CHECK (weekday BETWEEN 0 AND 6),
    -- minutos desde las 00:00: 960 = 16:00 y 1140 = 19:00
    start_minute smallint NOT NULL CONSTRAINT shift_start_minute_check CHECK (start_minute BETWEEN 0 AND 1439),
    end_minute smallint NOT NULL CONSTRAINT shift_end_minute_check CHECK (end_minute BETWEEN 1 AND 1440),
    CONSTRAINT shift_order_check CHECK (start_minute < end_minute)
);

-- dias sin atencion: feriados, vacaciones, imprevistos
CREATE TABLE blocked_day (
    day date PRIMARY KEY,
    reason text NOT NULL DEFAULT ''
);

CREATE TABLE reservation (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- codigo al azar para el link de la reserva: el id es correlativo y cualquiera podria adivinar el de otro
    code text NOT NULL CONSTRAINT reservation_code_key UNIQUE,
    -- inicio de la franja; la duracion y el cupo estan en internal/booking
    slot_start timestamptz NOT NULL,
    people smallint NOT NULL CONSTRAINT reservation_people_check CHECK (people BETWEEN 1 AND 2),
    name text NOT NULL,
    phone text NOT NULL,
    email text NOT NULL,
    -- en el paso 3 se agrega el estado "pendiente de pago"
    status text NOT NULL DEFAULT 'confirmed' CONSTRAINT reservation_status_check CHECK (status IN ('confirmed', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- la ocupacion se consulta por franja
CREATE INDEX reservation_slot_start_idx ON reservation (slot_start);
