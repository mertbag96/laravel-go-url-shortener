package models

import "time"

type Click struct {
	ID           int64     `json:"id"`
	LinkID       int64     `json:"link_id"`
	ReferrerHost *string   `json:"referrer_host"`
	UserAgent    *string   `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at"`

	Link *Link `json:"link,omitzero" model:"belongs_to"`
}
