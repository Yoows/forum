package Tools

import (
	"database/sql"
	"log"

	Models "forum/models"

	"golang.org/x/crypto/bcrypt"
)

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

func ReadUser(rows *sql.Rows) []Models.User {
	var user Models.User
	var users []Models.User
	for rows.Next() {
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username)
		HandleError(err, "Scanning tables users from db")
		users = append(users, user)
	}
	return users
}

func readPost(rows *sql.Rows) []Models.Post {
	var post Models.Post
	var posts []Models.Post
	for rows.Next() {
		err := rows.Scan(&post.ID, &post.Content, &post.ID_Category, &post.ID_User)
		HandleError(err, "Scanning tables posts from db")
		posts = append(posts, post)
	}
	return posts
}

func readCategory(rows *sql.Rows) []Models.Category {
	var category Models.Category
	var categories []Models.Category
	for rows.Next() {
		err := rows.Scan(&category.ID, &category.Content)
		HandleError(err, "Scanning tables categories from db")
		categories = append(categories, category)
	}
	return categories
}

func readComment(rows *sql.Rows) []Models.Comment {
	var comment Models.Comment
	var comments []Models.Comment
	for rows.Next() {
		err := rows.Scan(&comment.ID, &comment.Content)
		HandleError(err, "Scanning tables comments from db")
		comments = append(comments, comment)
	}
	return comments
}

func HandleError(err error, task string) {
	if err != nil {
		log.Printf("Error While %s | more=> %v\n", task, err)
	}
}

func CreateUser(email, password, username string) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO users(email, password, username) values(?,?,?)")
	HandleError(err, "preparing insertion of user")
	res, err := stmt.Exec(email, password, username)
	HandleError(err, "Excecuting insertion of user")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("email:%s username:%s ; user created\n", email, username)
	db.Close()
}

func CreateCategory(Content string) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO categories(content) values(?)")
	HandleError(err, "preparing insertion of category")
	res, err := stmt.Exec(Content)
	HandleError(err, "Excecuting insertion of category")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("category:%s created\n", Content)
	db.Close()
}

func CreatePost(Content string, id_category, id_user int) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO posts(post_content, id_category, id_user) values(?,?,?)")
	HandleError(err, "preparing insertion of post")
	res, err := stmt.Exec(Content, id_category, id_user)
	HandleError(err, "Excecuting insertion of post")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("Content:%s id_category:%d id_user:%d created\n", Content, id_category, id_user)
	db.Close()
}

/* func CreateComment(Content string, id_category, id_user int) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO posts(post_content, id_category, id_user) values(?,?,?)")
	HandleError(err, "preparing insertion of post")
	res, err := stmt.Exec(Content, id_category, id_user)
	HandleError(err, "Excecuting insertion of post")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("Content:%s id_category:%d id_user:%d created\n", Content, id_category, id_user)
	db.Close()
} */

func IfUserExist(username, email string) (Models.User, bool) {
	db := OpenDB()

	rowsUsers, err := db.Query("SELECT * FROM users")
	HandleError(err, "querying from users")

	var user Models.User
	users := ReadDatabase(db, rowsUsers, user).([]Models.User)

	for _, user := range users {
		if user.Username == username || user.Email == email {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func CheckCredentials(email, password string) (Models.User, bool) {
	db := OpenDB()

	rowsUsers, err := db.Query("SELECT * FROM users")
	HandleError(err, "querying from users")

	var user Models.User
	users := ReadDatabase(db, rowsUsers, user).([]Models.User)

	var hashedPassword string

	for _, user := range users {

		hashedPassword = user.Password
		err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

		if user.Email == email && err == nil {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func OpenDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	return db
}
