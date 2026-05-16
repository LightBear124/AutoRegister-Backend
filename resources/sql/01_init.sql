DROP TABLE IF EXISTS border_crossing_passengers;
DROP TABLE IF EXISTS border_crossings;
DROP TABLE IF EXISTS passengers;
DROP TABLE IF EXISTS passports;
DROP TABLE IF EXISTS flights;
DROP TABLE IF EXISTS terminals;
DROP TABLE IF EXISTS users;

CREATE TABLE terminals (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(20) NOT NULL UNIQUE
);

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    login VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    terminal_id BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_users_terminal
        FOREIGN KEY (terminal_id) REFERENCES terminals(id)
);

CREATE TABLE flights (
    id BIGSERIAL PRIMARY KEY,
    terminal_id BIGINT NOT NULL,
    flight_number VARCHAR(50) NOT NULL,
    direction VARCHAR(20) NOT NULL,
    route_name VARCHAR(255) NOT NULL,
    flight_date TIMESTAMP NOT NULL,
    status VARCHAR(30) NOT NULL,
    CONSTRAINT fk_flights_terminal
        FOREIGN KEY (terminal_id) REFERENCES terminals(id)
);

CREATE TABLE passports (
    id BIGSERIAL PRIMARY KEY,
    passport_number VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(255) NOT NULL,
    citizenship VARCHAR(100) NOT NULL,
    expiry_date DATE NOT NULL,
    description TEXT NOT NULL,
    image_url VARCHAR(500),
    video_url VARCHAR(500),
    status VARCHAR(20) NOT NULL DEFAULT 'active'
);

CREATE TABLE passengers (
    id BIGSERIAL PRIMARY KEY,
    flight_id BIGINT NOT NULL,
    passport_id BIGINT NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    seat_number VARCHAR(20) NOT NULL,
    birth_date DATE NOT NULL,
    previous_trips_count INTEGER NOT NULL DEFAULT 0,
    CONSTRAINT fk_passengers_flight
        FOREIGN KEY (flight_id) REFERENCES flights(id),
    CONSTRAINT fk_passengers_passport
        FOREIGN KEY (passport_id) REFERENCES passports(id)
);

CREATE TABLE border_crossings (
    id BIGSERIAL PRIMARY KEY,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    creator_id BIGINT NOT NULL,
    formed_at TIMESTAMP,
    completed_at TIMESTAMP,
    moderator_id BIGINT,
    terminal_id BIGINT NOT NULL,
    flight_id BIGINT NOT NULL,
    inspection_result VARCHAR(255),
    approved_count INTEGER NOT NULL DEFAULT 0,
    CONSTRAINT fk_border_crossings_creator
        FOREIGN KEY (creator_id) REFERENCES users(id),
    CONSTRAINT fk_border_crossings_moderator
        FOREIGN KEY (moderator_id) REFERENCES users(id),
    CONSTRAINT fk_border_crossings_terminal
        FOREIGN KEY (terminal_id) REFERENCES terminals(id),
    CONSTRAINT fk_border_crossings_flight
        FOREIGN KEY (flight_id) REFERENCES flights(id)
);

CREATE TABLE border_crossing_passengers (
    id BIGSERIAL PRIMARY KEY,
    border_crossing_id BIGINT NOT NULL,
    passenger_id BIGINT NOT NULL,
    queue_number INTEGER NOT NULL DEFAULT 1,
    decision VARCHAR(20) NOT NULL DEFAULT 'pending',
    is_main BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT fk_bcp_crossing
        FOREIGN KEY (border_crossing_id) REFERENCES border_crossings(id),
    CONSTRAINT fk_bcp_passenger
        FOREIGN KEY (passenger_id) REFERENCES passengers(id),
    CONSTRAINT uq_border_crossing_passenger UNIQUE (border_crossing_id, passenger_id)
);

CREATE UNIQUE INDEX uq_user_draft_crossing
ON border_crossings (creator_id)
WHERE status = 'draft';