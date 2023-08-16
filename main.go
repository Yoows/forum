package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("database open")

	ReadDatabase(db)
}

func ReadDatabase(db *sql.DB) {
	rows, err := db.Query("SELECT * FROM users")
	if err != nil {
		log.Println("database query error from users")
	}

	for rows.Next() {
		var id_user int
		var email string
		var password string
		var username string

		err = rows.Scan(&id_user, &email, &password, &username)

		if err != nil {
			log.Println("database scan error from users")
		}

		log.Println(id_user, email, password, username)
	}
}
