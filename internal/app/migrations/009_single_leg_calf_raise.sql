INSERT INTO exercises (id, slug, name, notes) VALUES
    (11, 'single-leg-calf-raise', 'Single-leg calf raise', 'Use support for balance only. Keep the working ankle aligned and lower under control without rolling the foot inward or outward.');

INSERT INTO exercise_steps (exercise_id, position, instruction) VALUES
    (11, 0, 'Stand on a flat floor with one hand lightly supported, shift your weight onto one foot, and bend the other leg behind you.'),
    (11, 1, 'Rise through the ball of the working foot while keeping the knee straight and the ankle aligned.'),
    (11, 2, 'Pause at the top, then lower the heel slowly to the floor before repeating.');

INSERT INTO exercise_images (exercise_id, variant, path, alt_text) VALUES
    (11, 'male', '/static/images/exercises/single-leg-calf-raise-male.webp', 'Male model showing the lowered and raised positions of a single-leg calf raise.'),
    (11, 'female', '/static/images/exercises/single-leg-calf-raise-female.webp', 'Female model showing the lowered and raised positions of a single-leg calf raise.');
