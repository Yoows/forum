package Tools

import (
	"database/sql"
	"log"

	Models "forum/models"
)

func ReadDatabase(db *sql.DB, rows *sql.Rows, lamda interface{}) interface{} {
	var result interface{}

	switch lamda.(type) {
	case Models.User:
		result = readUser(rows)

	case Models.Post:
		result = readPost(rows)

	case Models.Category:
		result = readCategory(rows)

	case Models.Comment:
		result = readComment(rows)
	}

	return result
}

func readUser(rows *sql.Rows) Models.User {
	var user Models.User
	err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username)
	handleScanError(err, "users")
	return user
}

func readPost(rows *sql.Rows) Models.Post {
	var post Models.Post
	err := rows.Scan(&post.ID, &post.Content, &post.ID_Category, &post.ID_User)
	handleScanError(err, "posts")
	return post
}

func readCategory(rows *sql.Rows) Models.Category {
	var category Models.Category
	err := rows.Scan(&category.ID, &category.Content)
	handleScanError(err, "category")
	return category
}

func readComment(rows *sql.Rows) Models.Comment {
	var comment Models.Comment
	err := rows.Scan(&comment.ID, &comment.Content)
	handleScanError(err, "comment")
	return comment
}

func handleScanError(err error, table string) {
	if err != nil {
		log.Printf("database scan error from %s: %v\n", table, err)
	}
}
