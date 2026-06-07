CREATE TABLE events (
    id BIGSERIAL PRIMARY KEY,
    device_id BIGINT NOT NULL,
    room_id BIGINT NOT NULL,

    action VARCHAR(10) NOT NULL CHECK (action IN ('on', 'off')),

    created_date TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_date TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_date TIMESTAMP NULL
);