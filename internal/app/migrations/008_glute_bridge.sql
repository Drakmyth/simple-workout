INSERT INTO exercises (id, slug, name, notes) VALUES
    (10, 'glute-bridge', 'Glute bridge', 'Keep the ribs down and avoid arching the lower back or pushing through the toes.');

INSERT INTO exercise_steps (exercise_id, position, instruction) VALUES
    (10, 0, 'Lie on your back with knees bent, feet flat about hip-width apart, and arms resting at your sides.'),
    (10, 1, 'Brace your torso and squeeze your glutes to lift your hips.'),
    (10, 2, 'Stop when your shoulders, hips, and knees form a straight line, then lower under control.');

INSERT INTO exercise_images (exercise_id, variant, path, alt_text) VALUES
    (10, 'male', '/static/images/exercises/glute-bridge-male.webp', 'Male model showing the lowered and raised positions of a glute bridge.'),
    (10, 'female', '/static/images/exercises/glute-bridge-female.webp', 'Female model showing the lowered and raised positions of a glute bridge.');
