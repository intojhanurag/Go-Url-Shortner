// internal/models/url.go
package models

import "time"

type URL struct {
    ID        int       `db:"id"`
    ShortCode string    `db:"short_code"`
    LongURL   string    `db:"long_url"`
    CreatedAt time.Time `db:"created_at"`
}

type Click struct {
    ID        int       `db:"id"`
    URLID     int       `db:"url_id"`
    IP        string    `db:"ip"`
    Country   string    `db:"country"`
    CreatedAt time.Time `db:"created_at"`
}
