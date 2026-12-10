-- Existing members keep their current enrolment policy. Preserve the users table and its setup history.
ALTER TABLE users ADD COLUMN must_enrol_factor bool NOT NULL DEFAULT false;
