CREATE TABLE measurements (
    id BIGSERIAL PRIMARY KEY,
    device_id BIGINT NOT NULL,
    room_id BIGINT NOT NULL,
    value DOUBLE PRECISION NOT NULL,

    created_date TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_date TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_date TIMESTAMP NULL,

    CONSTRAINT fk_measurements_device
        FOREIGN KEY (device_id)
        REFERENCES devices(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_measurements_room
        FOREIGN KEY (room_id)
        REFERENCES rooms(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_measurements_device_id
    ON measurements(device_id);

CREATE INDEX idx_measurements_room_id
    ON measurements(room_id);

CREATE INDEX idx_measurements_created_date
    ON measurements(created_date);