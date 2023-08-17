package main

import (
	"database/sql"
	"log"
	"net/http"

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
	Tools.HandleError(err, "querying from users")
	/*******************/
	rowsPosts, err := db.Query("SELECT * FROM posts")
	Tools.HandleError(err, "querying from posts")
	/*******************/
	rowsCategories, err := db.Query("SELECT * FROM categories")
	Tools.HandleError(err, "querying from categories")
	/*******************/
	rowsComments, err := db.Query("SELECT * FROM comments")
	Tools.HandleError(err, "querying from comments")

	var user Models.User
	var post Models.Post
	var category Models.Category
	var comment Models.Comment

	users := Tools.ReadDatabase(db, rowsUsers, user).([]Models.User)
	posts := Tools.ReadDatabase(db, rowsPosts, post).([]Models.Post)
	categories := Tools.ReadDatabase(db, rowsCategories, category).([]Models.Category)
	comments := Tools.ReadDatabase(db, rowsComments, comment).([]Models.Comment)

	_, _, _, _ = users, posts, categories, comments

	http.HandleFunc("/", LoginHandler)
	/*******************/
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./views/static/css/"))))
	/*******************/
	log.Println("Server started and listenning on port", Tools.Port)
	log.Println("http://localhost" + Tools.Port)
	log.Fatal(http.ListenAndServe(Tools.Port, nil))
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	Tools.RenderTemplate(w, "index", nil)
}
