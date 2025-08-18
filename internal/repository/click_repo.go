package repository

import "database/sql"

type ClickRepository struct {
    DB *sql.DB
}

func (r *ClickRepository) Insert(urlID int, ip, country string) error {
    _, err := r.DB.Exec(
        "INSERT INTO clicks (url_id, ip, country, created_at) VALUES ($1, $2, $3, NOW())",
        urlID, ip, country,
    )
    return err
}

func (r *ClickRepository) Count(urlID int) (int, error) {
    var count int
    err := r.DB.QueryRow("SELECT COUNT(*) FROM clicks WHERE url_id=$1", urlID).Scan(&count)
    return count, err
}
