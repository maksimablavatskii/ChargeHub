CREATE TABLE connectors (
    id BIGSERIAL PRIMARY KEY,
    station_id BIGINT NOT NULL REFERENCES stations(id),
    external_id TEXT NOT NULL,
    connector_type TEXT NOT NULL,
    max_power_kw NUMERIC(7,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (station_id, external_id),
    CHECK (max_power_kw > 0)
);
