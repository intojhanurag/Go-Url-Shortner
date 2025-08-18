package repository

import (
    "database/sql"
    "time"
)

type URLRepository struct {
    DB *sql.DB
}

func (r *URLRepository) SaveURL(shortCode, longURL string) error {
    _, err := r.DB.Exec(
        `INSERT INTO urls (short_code, long_url, created_at) VALUES ($1, $2, $3)`,
        shortCode, longURL, time.Now(),
    )
    return err
}

func (r *URLRepository) Exists(shortCode string) (bool, error) {
    var exists bool
    err := r.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM urls WHERE short_code=$1)`, shortCode).Scan(&exists)
    return exists, err
}


func (r *URLRepository) FindByShortCode(code string) (int, string, error) {
    var id int
    var longURL string
    err := r.DB.QueryRow("SELECT id, long_url FROM urls WHERE short_code=$1", code).Scan(&id, &longURL)
    return id, longURL, err
}

func (r *URLRepository) FindID(code string) (int, error) {
    var id int
    err := r.DB.QueryRow("SELECT id FROM urls WHERE short_code=$1", code).Scan(&id)
    return id, err
}