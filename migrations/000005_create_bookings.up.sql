CREATE TABLE bookings (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    connector_id BIGINT NOT NULL REFERENCES connectors(id),
    partner_booking_id TEXT,
    idempotency_key TEXT NOT NULL,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (end_at > start_at),
    CHECK (status IN ('pending', 'confirmed', 'rejected', 'cancelled')),
    UNIQUE (user_id, idempotency_key)
);

CREATE INDEX idx_bookings_user_id_start_at ON bookings (user_id, start_at);
CREATE INDEX idx_bookings_connector_id_start_at_end_at ON bookings (connector_id, start_at, end_at);
CREATE INDEX idx_bookings_pending ON bookings (created_at, id) WHERE status = 'pending';
