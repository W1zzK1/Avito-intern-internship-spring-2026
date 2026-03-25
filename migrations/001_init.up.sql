CREATE TABLE IF NOT EXISTS users
(
    id            UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    role          VARCHAR(10)         NOT NULL CHECK (role IN ('admin', 'user')),
    created_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);


CREATE TABLE IF NOT EXISTS rooms
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    capacity    INTEGER,
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS schedules
(
    id           UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    room_id      UUID      NOT NULL REFERENCES rooms (id) ON DELETE CASCADE,
    days_of_week INTEGER[] NOT NULL,
    start_time   TIME      NOT NULL,
    end_time     TIME      NOT NULL,
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE (room_id)
);


CREATE TABLE IF NOT EXISTS slots
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    room_id    UUID                     NOT NULL REFERENCES rooms (id) ON DELETE CASCADE,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time   TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE (room_id, start_time)
);

CREATE INDEX idx_slots_room_date ON slots (room_id, start_time);
CREATE INDEX idx_slots_start_time ON slots (start_time);


CREATE TABLE IF NOT EXISTS bookings
(
    id              UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    slot_id         UUID        NOT NULL REFERENCES slots (id) ON DELETE CASCADE,
    user_id         UUID        NOT NULL REFERENCES users (id),
    status          VARCHAR(20) NOT NULL CHECK (status IN ('active', 'cancelled')),
    conference_link TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_bookings_user_id ON bookings (user_id);
CREATE INDEX idx_bookings_slot_id ON bookings (slot_id);
CREATE INDEX idx_bookings_status ON bookings (status);

INSERT INTO users (id, email, role, password_hash)
VALUES ('00000000-0000-0000-0000-000000000001', 'admin@test.com', 'admin', ''),
       ('00000000-0000-0000-0000-000000000002', 'user@test.com', 'user', '')
ON CONFLICT DO NOTHING;