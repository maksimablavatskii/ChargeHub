package domain

import "time"

type Station struct {
	ID         int64     `json:"id"`
	PartnerID  int64     `json:"partner_id"`
	ExternalID string    `json:"external_id"`
	Name       string    `json:"name"`
	Address    string    `json:"address"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	CreatedAt  time.Time `json:"created_at"`
}
