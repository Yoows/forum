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
	defer log.Println("database closed")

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

	users := Tools.ReadDatabase(db, rowsUsers, user).([]Models.User)
	posts := Tools.ReadDatabase(db, rowsPosts, post).([]Models.Post)
	categories := Tools.ReadDatabase(db, rowsCategories, category).([]Models.Category)
	comments := Tools.ReadDatabase(db, rowsComments, comment).([]Models.Comment)

	for _, v := range users {
		fmt.Println(v.ID, v.Email, v.Password, v.Username)
	}

	for _, v := range posts {
		fmt.Println(v.Content)
	}

	for _, v := range categories {
		fmt.Println(v.Content)
	}

	for _, v := range comments {
		fmt.Println(v.Content)
	}
}
