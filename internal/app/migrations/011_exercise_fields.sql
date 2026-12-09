ALTER TABLE workout_exercises ADD COLUMN fields TEXT NOT NULL DEFAULT '{}'
    CHECK (json_valid(fields));
