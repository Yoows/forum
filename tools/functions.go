package Tools

import (
	"database/sql"
	"log"
	"time"

	Controllers "forum/controllers"
	Models "forum/models"
)

func OpenDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func ReadDatabase(db *sql.DB, rows *sql.Rows, lamda interface{}) interface{} {
	var result interface{}

	switch lamda.(type) {
	case Models.User:
		result = Controllers.ReadUser(rows)

	case Models.Post:
		result = Controllers.ReadPost(rows)

	case Models.Category:
		result = Controllers.ReadCategory(rows)

	case Models.Comment:
		result = Controllers.ReadComment(rows)
	}

	return result
}

// Determine if the session has expired or not
func IsExpired(expiry time.Time) bool {
	return time.Now().After(expiry)
}

func HandleError(err error, task string) {
	if err != nil {
		log.Printf("Error While %s | more=> %v\n", task, err)
	}
}
