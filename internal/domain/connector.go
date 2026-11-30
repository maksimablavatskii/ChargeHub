package domain

import "time"

type Connector struct {
	ID            int64     `json:"id"`
	StationID     int64     `json:"station_id"`
	ExternalID    string    `json:"external_id"`
	ConnectorType string    `json:"connector_type"`
	MaxPowerKW    float64   `json:"max_power_kw"`
	CreatedAt     time.Time `json:"created_at"`
}
