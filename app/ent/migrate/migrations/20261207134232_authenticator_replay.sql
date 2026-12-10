-- Preserve the users table and its AUTOINCREMENT high-water mark.
ALTER TABLE users ADD COLUMN second_factor_last_step integer NOT NULL DEFAULT -1;
