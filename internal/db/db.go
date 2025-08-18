package db

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
   
    host := "localhost"
    port := 5432
    user := "postgres"
    password := "yourpassword" // <-- use the password you set in Docker
    dbname := "urlshortner"

    psqlInfo := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
        host, port, user, password, dbname,
    )

    db, err := sql.Open("postgres", psqlInfo)
    if err != nil {
        return nil, err
    }

    
    if err := db.Ping(); err != nil {
        return nil, err
    }

    return db, nil
}