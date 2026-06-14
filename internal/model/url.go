package model

import "time"

type User struct {
	ID        int64     `json:"id`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type URL struct {
	ID        int64      `json:"id"`
	UserID    *int64     `json:"user_id"`
	LongURL   string     `json:"long_url"`
	ShortCode string     `json:"short_code"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Click struct {
	ID        int64     `json:"id"`
	URLID     int64     `json:"url_id"`
	ClickedAt time.Time `json:"clicked_at"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
}
