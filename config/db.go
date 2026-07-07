package config


import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func ConnectDB() {
	var err error

	connStr := "host=localhost port=5432 user=postgres password=password123 dbname=TICKECTING-DATABASE sslmode=disable"

	DB, err = sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	log.Println("Database connected successfully")
}