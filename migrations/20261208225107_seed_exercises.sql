-- +goose Up
INSERT INTO exercises (
    level_id, order_index, slug, exercise_type,
    correct_answer, expected_unit, tolerance, hint, procedure, points_reward
) VALUES
-- ============================================================================
-- UNIDAD 1 - NIVEL 1: Voltaje, corriente y resistencia
-- ============================================================================
(
    (SELECT id FROM levels WHERE level_number = 1), 1, 'u1-n1-ex1', 'multiple_choice',
    'b', '', 0,
    'Piensa en la unidad nombrada en honor a Alessandro Volta.',
    'La diferencia de potencial o voltaje se mide en Voltios (V).',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 1), 2, 'u1-n1-ex2', 'multiple_choice',
    'a', '', 0,
    'Es la magnitud que indica cuánta carga pasa por un punto en un segundo.',
    'La corriente eléctrica (I) representa el flujo de carga eléctrica a través de un conductor y se mide en Amperios (A).',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 1), 3, 'u1-n1-ex3', 'numeric',
    '2200', 'ohm', 0.1,
    'El prefijo kilo (k) multiplica la unidad base por 1000.',
    '2.2 kΩ × 1000 = 2200 Ω.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 1), 4, 'u1-n1-ex4', 'numeric',
    '0.5', 'A', 0.01,
    'El prefijo mili (m) divide la unidad base entre 1000.',
    '500 mA ÷ 1000 = 0.5 A.',
    25
),

-- ============================================================================
-- UNIDAD 1 - NIVEL 2: Ley de Ohm y potencia
-- ============================================================================
(
    (SELECT id FROM levels WHERE level_number = 2), 1, 'u1-n2-ex1', 'multiple_choice',
    'c', '', 0,
    'Despeja la corriente de la Ley de Ohm: I = V / R.',
    'Con V = 12 V y R = 8 Ω: I = 12 V / 8 Ω = 1.5 A.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 2), 2, 'u1-n2-ex2', 'multiple_choice',
    'a', '', 0,
    'Para hallar el voltaje, multiplica la corriente por la resistencia: V = I · R.',
    'Con I = 10 A y R = 3 Ω: V = 10 A × 3 Ω = 30 V.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 2), 3, 'u1-n2-ex3', 'multiple_choice',
    'd', '', 0,
    'Despeja la resistencia de la Ley de Ohm: R = V / I.',
    'Con V = 96 V e I = 4 A: R = 96 V / 4 A = 24 Ω.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 2), 4, 'u1-n2-ex4', 'numeric',
    '202.5', 'W', 0.1,
    'Primero calcula la corriente I = V / R y luego usa la fórmula de potencia P = V · I.',
    'I = 45 V / 10 Ω = 4.5 A. Luego P = 45 V × 4.5 A = 202.5 W.',
    25
),

-- ============================================================================
-- UNIDAD 2 - NIVEL 3: Serie y paralelo
-- ============================================================================
(
    (SELECT id FROM levels WHERE level_number = 3), 1, 'u2-n3-ex1', 'numeric',
    '60', 'ohm', 0.1,
    'En serie, la resistencia equivalente es la suma directa de todas las resistencias.',
    'RT = R1 + R2 + R3 = 10 Ω + 20 Ω + 30 Ω = 60 Ω.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 3), 2, 'u2-n3-ex2', 'numeric',
    '3', 'ohm', 0.05,
    'Para dos resistencias en paralelo usa RT = (R1 · R2) / (R1 + R2).',
    'RT = (12 Ω × 4 Ω) / (12 Ω + 4 Ω) = 48 / 16 = 3 Ω.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 3), 3, 'u2-n3-ex3', 'multiple_choice',
    'b', '', 0,
    'Recuerda que los elementos en paralelo están conectados a los mismos dos nodos.',
    'En una conexión en paralelo, todos los elementos comparten el mismo voltaje.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 3), 4, 'u2-n3-ex4', 'numeric',
    '12', 'ohm', 0.05,
    'Reduce primero el paralelo de R2 (6 Ω) y R3 (3 Ω), y suma el resultado a R1 (10 Ω).',
    'Rp = (6 × 3) / (6 + 3) = 2 Ω. Luego RT = 10 Ω + 2 Ω = 12 Ω.',
    25
),

-- ============================================================================
-- UNIDAD 2 - NIVEL 4: Divisores de voltaje y corriente
-- ============================================================================
(
    (SELECT id FROM levels WHERE level_number = 4), 1, 'u2-n4-ex1', 'numeric',
    '9.23', 'A', 0.05,
    'Usa el divisor de corriente: I2 = (IT · R1) / (R1 + R2).',
    'I2 = (15 A × 8 Ω) / (8 Ω + 5 Ω) = 120 / 13 ≈ 9.23 A.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 4), 2, 'u2-n4-ex2', 'numeric',
    '1.67', 'V', 0.02,
    'Suma todas las resistencias en serie para hallar RT y aplica V4 = (VT · R4) / RT.',
    'RT = 40 + 3 + 7 + 10 = 60 Ω. V4 = (10 V × 10 Ω) / 60 Ω ≈ 1.67 V.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 4), 3, 'u2-n4-ex3', 'numeric',
    '459.46', 'V', 0.1,
    'Aplica el divisor de voltaje para R1: V1 = (VT · R1) / (R1 + R2).',
    'RT = 1700 + 2000 = 3700 Ω. V1 = (1000 V × 1700 Ω) / 3700 Ω ≈ 459.46 V.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 4), 4, 'u2-n4-ex4', 'numeric',
    '18750', 'A', 1,
    'En el divisor de corriente para R1, multiplica IT por la resistencia opuesta (R2).',
    'I1 = (50000 A × 900 Ω) / (1500 Ω + 900 Ω) = 45000000 / 2400 = 18750 A.',
    25
),

-- ============================================================================
-- UNIDAD 3 - NIVEL 5: Leyes de Kirchhoff
-- ============================================================================
(
    (SELECT id FROM levels WHERE level_number = 5), 1, 'u3-n5-ex1', 'multiple_choice',
    'b', '', 0,
    'La suma de corrientes que entran al nodo debe ser igual a la suma de las que salen.',
    'Si salen 105 A por R1 y entran 50 A por R3, por R2 deben entrar 105 A - 50 A = 55 A hacia arriba.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 5), 2, 'u3-n5-ex2', 'multiple_choice',
    'd', '', 0,
    'Por LVK, el voltaje de la fuente se reparte entre todas las caídas de tensión de la malla.',
    'V1 = 1500 V - (100 V + 80 V + 295 V + 350 V) = 1500 V - 825 V = 675 V.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 5), 3, 'u3-n5-ex3', 'numeric',
    '2290', 'A', 0.1,
    'Aplica LCK en el Nodo 1: I_in = I_out, es decir, 510 A + I3 = 2800 A.',
    'I3 = 2800 A - 510 A = 2290 A.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 5), 4, 'u3-n5-ex4', 'numeric',
    '200', 'V', 0.1,
    'Por LVK, el voltaje total de la fuente es igual a la suma de las caídas en la malla cerrada.',
    'VT = 50 V + 90 V + 60 V = 200 V.',
    25
),

-- ============================================================================
-- UNIDAD 3 - NIVEL 6: Introducción a nodos y mallas
-- ============================================================================
(
    (SELECT id FROM levels WHERE level_number = 6), 1, 'u3-n6-ex1', 'multiple_choice',
    'a', '', 0,
    'Antes de nombrar V1, V2, ..., Vn necesitas un punto de referencia con 0 V.',
    'El primer paso en el análisis nodal es elegir un nodo de referencia (tierra) con potencial de 0 V.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 6), 2, 'u3-n6-ex2', 'multiple_choice',
    'c', '', 0,
    'En cada nodo se igualan las corrientes que entran con las que salen.',
    'El análisis de nodos se basa en la Ley de Corriente de Kirchhoff (LCK) combinada con la Ley de Ohm.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 6), 3, 'u3-n6-ex3', 'numeric',
    '12', 'V', 0.01,
    'Un nodo conectado directamente a una fuente de voltaje referenciada a tierra toma el valor de esa fuente.',
    'Como la fuente de 12 V conecta directamente el nodo V1 con tierra (0 V), V1 = 12 V.',
    25
),
(
    (SELECT id FROM levels WHERE level_number = 6), 4, 'u3-n6-ex4', 'numeric',
    '2', 'A', 0.01,
    'Usa la diferencia de potencial entre ambos nodos dividida entre la resistencia: I = (VA - VB) / R.',
    'I = (10 V - 4 V) / 3 Ω = 6 V / 3 Ω = 2 A.',
    25
);

-- +goose Down
DELETE FROM exercises
WHERE slug IN (
    'u1-n1-ex1', 'u1-n1-ex2', 'u1-n1-ex3', 'u1-n1-ex4',
    'u1-n2-ex1', 'u1-n2-ex2', 'u1-n2-ex3', 'u1-n2-ex4',
    'u2-n3-ex1', 'u2-n3-ex2', 'u2-n3-ex3', 'u2-n3-ex4',
    'u2-n4-ex1', 'u2-n4-ex2', 'u2-n4-ex3', 'u2-n4-ex4',
    'u3-n5-ex1', 'u3-n5-ex2', 'u3-n5-ex3', 'u3-n5-ex4',
    'u3-n6-ex1', 'u3-n6-ex2', 'u3-n6-ex3', 'u3-n6-ex4'
);
