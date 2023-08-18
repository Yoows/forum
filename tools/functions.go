package Tools

import (
	"database/sql"
	"log"
	"time"

	Models "forum/models"
)

func OpenDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func HandleError(err error, task string) {
	if err != nil {
		log.Printf("Error While %s | more=> %v\n", task, err)
	}
}

func ReadDatabase(db *sql.DB, rows *sql.Rows, lamda interface{}) interface{} {
	var result interface{}

	switch lamda.(type) {
	case Models.User:
		result = ReadUser(rows)

	case Models.Post:
		result = readPost(rows)

	case Models.Category:
		result = readCategory(rows)

	case Models.Comment:
		result = readComment(rows)
	}

	return result
}

// Determine if the session has expired or not
type Session struct {
	Token    string
	Username string
	Expiry   time.Time
}

func (s Session) isExpired() bool {
	return s.Expiry.Before(time.Now())
}
