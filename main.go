package main

import (
	"database/sql"
	"fmt"
	"log"

	Models "forum/models"
	Tools "forum/tools"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("database open")

	rowsUsers, err := db.Query("SELECT * FROM users")
	rowsPosts, err := db.Query("SELECT * FROM posts")
	rowsCategories, err := db.Query("SELECT * FROM categories")
	rowsComments, err := db.Query("SELECT * FROM comments")
	if err != nil {
		log.Println(err)
	}

	var user Models.User
	var post Models.Post
	var category Models.Category
	var comment Models.Comment

	user = Tools.ReadDatabase(db, rowsUsers, user).(Models.User)
	post = Tools.ReadDatabase(db, rowsPosts, post).(Models.Post)
	category = Tools.ReadDatabase(db, rowsCategories, category).(Models.Category)
	comment = Tools.ReadDatabase(db, rowsComments, comment).(Models.Comment)

	fmt.Println(user.ID, user.Email)
}
