ALTER TABLE exercises ADD COLUMN reps_per_side INTEGER NOT NULL DEFAULT 0 CHECK (reps_per_side IN (0, 1));

UPDATE exercises
SET reps_per_side = 1
WHERE slug IN ('one-arm-dumbbell-row', 'single-leg-calf-raise', 'dead-bug');
