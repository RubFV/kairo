-- +goose Up
CREATE TABLE users (
    id BIGSERIAL,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(100) NOT NULL,
    password_hash TEXT NOT NULL,
    total_xp INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_users PRIMARY KEY (id),
    CONSTRAINT uq_users_username UNIQUE (username),
    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT chk_users_total_xp CHECK (total_xp >= 0)
);

CREATE TABLE levels (
    id SMALLSERIAL,
    unit_number SMALLINT NOT NULL,
    level_number SMALLINT NOT NULL,
    slug VARCHAR(60) NOT NULL,
    title VARCHAR(120) NOT NULL,

    CONSTRAINT pk_levels PRIMARY KEY (id),
    CONSTRAINT uq_levels_slug UNIQUE (slug),
    CONSTRAINT uq_levels_number UNIQUE (level_number),
    CONSTRAINT chk_levels_unit CHECK (unit_number BETWEEN 1 AND 3),
    CONSTRAINT chk_levels_number CHECK (level_number BETWEEN 1 AND 6)
);

CREATE TABLE exercises (
    id BIGSERIAL,
    level_id SMALLINT NOT NULL,
    order_index SMALLINT NOT NULL,
    slug VARCHAR(80) NOT NULL,
    exercise_type VARCHAR(20) NOT NULL,
    correct_answer VARCHAR(50) NOT NULL, -- ej. 'c' o '9.23'
    expected_unit VARCHAR(10) NOT NULL DEFAULT '', -- ej. 'V', 'A', 'ohm', 'W' o '' si es opción múltiple
    tolerance NUMERIC(8, 4) NOT NULL DEFAULT 0.05, -- margen de redondeo
    hint TEXT NOT NULL, -- pista al primer error
    procedure TEXT NOT NULL, -- procedimiento correcto al finalizar
    points_reward INT NOT NULL DEFAULT 25,

    CONSTRAINT pk_exercises PRIMARY KEY (id),
    CONSTRAINT uq_exercises_slug UNIQUE (slug),
    CONSTRAINT uq_exercises_level_order UNIQUE (level_id, order_index),
    CONSTRAINT fk_exercises_level FOREIGN KEY (level_id)
        REFERENCES levels(id) ON DELETE CASCADE,
    CONSTRAINT chk_exercises_type CHECK (exercise_type IN ('multiple_choice', 'numeric')),
    CONSTRAINT chk_exercises_order CHECK (order_index BETWEEN 1 AND 4),
    CONSTRAINT chk_exercises_tolerance CHECK (tolerance >= 0),
    CONSTRAINT chk_exercises_points CHECK (points_reward >= 0)
);

CREATE TABLE user_level_progress (
    user_id BIGINT NOT NULL,
    level_id SMALLINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    correct_count SMALLINT NOT NULL DEFAULT 0,
    wrong_count SMALLINT NOT NULL DEFAULT 0,
    score INT NOT NULL DEFAULT 0,
    completed_at TIMESTAMPTZ,

    CONSTRAINT pk_user_level_progress PRIMARY KEY (user_id, level_id),
    CONSTRAINT fk_ulp_user FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_ulp_level FOREIGN KEY (level_id)
        REFERENCES levels(id) ON DELETE CASCADE,
    CONSTRAINT chk_ulp_status CHECK (status IN ('pending', 'completed')),
    CONSTRAINT chk_ulp_counts CHECK (correct_count >= 0 AND wrong_count >= 0 AND score >= 0)
);

CREATE TABLE user_exercise_attempts (
    id BIGSERIAL,
    user_id BIGINT NOT NULL,
    exercise_id BIGINT NOT NULL,
    submitted_answer VARCHAR(50) NOT NULL,
    submitted_unit VARCHAR(10) NOT NULL DEFAULT '',
    is_correct BOOLEAN NOT NULL,
    points_earned INT NOT NULL DEFAULT 0,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_user_exercise_attempts PRIMARY KEY (id),
    CONSTRAINT fk_uea_user FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_uea_exercise FOREIGN KEY (exercise_id)
        REFERENCES exercises(id) ON DELETE CASCADE,
    CONSTRAINT chk_uea_points CHECK (points_earned >= 0)
);

CREATE INDEX idx_uea_user_exercise ON user_exercise_attempts(user_id, exercise_id);

INSERT INTO levels (unit_number, level_number, slug, title) VALUES
(1, 1, 'voltaje-corriente-resistencia', 'Voltaje, corriente y resistencia'),
(1, 2, 'ley-de-ohm-potencia', 'Ley de Ohm y potencia'),
(2, 3, 'serie-paralelo', 'Serie y paralelo'),
(2, 4, 'divisores-voltaje-corriente', 'Divisores de voltaje y corriente'),
(3, 5, 'leyes-de-kirchhoff', 'Leyes de Kirchhoff'),
(3, 6, 'introduccion-nodos-mallas', 'Introducción a nodos y mallas');

-- +goose Down
DROP TABLE IF EXISTS user_exercise_attempts;
DROP TABLE IF EXISTS user_level_progress;
DROP TABLE IF EXISTS exercises;
DROP TABLE IF EXISTS levels;
DROP TABLE IF EXISTS users;
