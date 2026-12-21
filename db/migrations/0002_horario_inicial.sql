-- horario inicial: lunes (1) a viernes (5) de 16:00 (960) a 19:00 (1140)
-- para sumar la mañana de 9 a 12, una migracion nueva con: INSERT INTO shift (weekday, start_minute, end_minute) SELECT d, 540, 720 FROM generate_series(1, 5) AS d;
INSERT INTO shift (weekday, start_minute, end_minute)
SELECT d, 960, 1140 FROM generate_series(1, 5) AS d;
