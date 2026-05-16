INSERT INTO terminals (name, code) VALUES
('Терминал A', 'A'),
('Терминал B', 'B');

INSERT INTO users (login, password_hash, full_name, role, terminal_id) VALUES
('operator1', 'test_hash_1', 'Оператор Терминала A', 'operator', 1),
('operator2', 'test_hash_2', 'Оператор Терминала B', 'operator', 2),
('moderator1', 'test_hash_3', 'Главный модератор', 'moderator', NULL);

INSERT INTO flights (
    terminal_id,
    flight_number,
    direction,
    route_name,
    flight_date,
    status
) VALUES
(1, 'SU100', 'departure', 'Москва — Стамбул', '2026-04-10 10:30:00', 'boarding'),
(1, 'SU101', 'arrival',   'Анталья — Москва', '2026-04-10 12:20:00', 'arrived'),
(2, 'DP200', 'departure', 'Санкт-Петербург — Дубай', '2026-04-10 11:15:00', 'boarding'),
(2, 'DP201', 'arrival',   'Ереван — Санкт-Петербург', '2026-04-10 13:40:00', 'arrived');

INSERT INTO passports (
    passport_number,
    full_name,
    citizenship,
    expiry_date,
    description,
    image_url,
    video_url,
    status
) VALUES
(
    '4510 123456',
    'Иванов Иван Иванович',
    'Российская Федерация',
    '2032-05-12',
    'Паспорт гражданина Российской Федерации, зарегистрированный в системе автоматического паспортного контроля.',
    'http://localhost:9000/media/passport1.jpg',
    'http://localhost:9000/media/passport1.mp4',
    'active'
),
(
    '4015 654321',
    'Петров Пётр Петрович',
    'Российская Федерация',
    '2031-11-03',
    'Паспорт гражданина Российской Федерации, доступный для проверки в системе контроля.',
    'http://localhost:9000/media/passport2.jpg',
    'http://localhost:9000/media/passport2.mp4',
    'active'
),
(
    '71 2345678',
    'Smith John Michael',
    'Соединённые Штаты Америки',
    '2033-02-21',
    'Паспорт иностранного гражданина, внесённый в систему автоматического паспортного контроля.',
    'http://localhost:9000/media/passport3.jpg',
    'http://localhost:9000/media/passport3.mp4',
    'active'
),
(
    'EJ3456789',
    'Chen Li Wei',
    'Китайская Народная Республика',
    '2030-09-10',
    'Паспорт иностранного гражданина, зарегистрированный для прохождения проверки на границе.',
    'http://localhost:9000/media/passport4.jpg',
    'http://localhost:9000/media/passport4.mp4',
    'active'
),
(
    'PA2345678',
    'Garcia Maria Elena',
    'Испания',
    '2034-07-01',
    'Паспорт гражданина Испании, заведённый в системе контроля документов.',
    'http://localhost:9000/media/passport5.jpg',
    'http://localhost:9000/media/passport5.mp4',
    'active'
),
(
    'FR998877',
    'Dupont Claire Marie',
    'Франция',
    '2031-08-18',
    'Паспорт гражданина Франции, внесённый в систему контроля.',
    'http://localhost:9000/media/passport6.jpg',
    'http://localhost:9000/media/passport6.mp4',
    'active'
);

INSERT INTO passengers (
    flight_id,
    passport_id,
    full_name,
    seat_number,
    birth_date,
    previous_trips_count
) VALUES
(1, 1, 'Иванов Иван Иванович', '12A', '1995-04-17', 3),
(1, 3, 'Smith John Michael', '12B', '1990-07-11', 5),
(1, 5, 'Garcia Maria Elena', '14C', '1988-03-25', 4),

(2, 2, 'Петров Пётр Петрович', '5D', '1992-12-01', 2),
(2, 4, 'Chen Li Wei', '6A', '1987-09-09', 6),

(3, 6, 'Dupont Claire Marie', '9F', '1994-01-20', 1),
(3, 1, 'Иванов Иван Иванович', '10A', '1995-04-17', 3),

(4, 5, 'Garcia Maria Elena', '2C', '1988-03-25', 4),
(4, 2, 'Петров Пётр Петрович', '3B', '1992-12-01', 2);

INSERT INTO border_crossings (
    status,
    created_at,
    creator_id,
    formed_at,
    completed_at,
    moderator_id,
    terminal_id,
    flight_id,
    inspection_result,
    approved_count
) VALUES
(
    'draft',
    NOW(),
    1,
    NULL,
    NULL,
    NULL,
    1,
    1,
    'Черновик проверки по рейсу SU100',
    0
),
(
    'completed',
    NOW(),
    2,
    NOW(),
    NOW(),
    3,
    2,
    4,
    'Проверка завершена, пассажиры обработаны',
    2
);

INSERT INTO border_crossing_passengers (
    border_crossing_id,
    passenger_id,
    queue_number,
    decision,
    is_main
) VALUES
(2, 8, 1, 'allowed', true),
(2, 9, 2, 'allowed', false);

UPDATE border_crossings
SET approved_count = (
    SELECT COUNT(*)
    FROM border_crossing_passengers bcp
    WHERE bcp.border_crossing_id = border_crossings.id
      AND bcp.decision = 'allowed'
);