INSERT INTO organisations (id, name)
VALUES (1, 'Demo Municipality')
ON CONFLICT (id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('organisations', 'id'),
              GREATEST((SELECT MAX(id) FROM organisations), 1));
              