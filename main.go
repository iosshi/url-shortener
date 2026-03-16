package main

import (
	"database/sql"
	"log"
	"math/rand"
	"net/http"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func main() {
	connStr := "user=postgres password=postgres dbname=mydb sslmode=disable host=localhost port=5432"
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("Не удалось подключиться к базе данных:", err)
	}
	err = InitDB()
	if err != nil {
		panic(err)
	}

	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/go/", GetHandler)
	http.HandleFunc("/shorten", PostHandler)

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
