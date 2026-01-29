package db

import (
	"database/sql"
	"os"
	"log"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error){
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment")
	}

	dsn := os.Getenv("DATABASE_URL")
	db, err := sql.Open("postgres", dsn) 
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("CANNOT CONNECT TO DB: %v. \nCheck if DATABASE_URL is set! Current value: '%s'", err, dsn)
	}
	return db, nil
}
