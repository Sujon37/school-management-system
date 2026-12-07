ALTER TABLE users ADD COLUMN name TEXT NOT NULL DEFAULT '';

UPDATE users
SET name = 'System Admin'
WHERE role = 'admin' AND name = '';