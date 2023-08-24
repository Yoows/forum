package Tools

import (
	"database/sql"
	"log"

	Models "forum/models"
)

func ReadComment(rows *sql.Rows) []Models.Comment {
	var comment Models.Comment
	var comments []Models.Comment
	for rows.Next() {
		err := rows.Scan(&comment.ID, &comment.Content)
		if err != nil {
			HandleError(err, "Scanning tables comments from db")
			return comments
		}
		comments = append(comments, comment)
	}
	return comments
}

func CreateComment(comment_content string, id_comment, id_post int) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO comments(id_comment, comment_content, id_post) values(?,?,?)")
	if err != nil {
		HandleError(err, "preparing insertion of post")
		return
	}
	res, err := stmt.Exec(id_comment, comment_content, id_post)
	if err != nil {
		HandleError(err, "Excecuting insertion of post")
		return
	}
	res.RowsAffected()
	log.Printf("Comment_content:%s id_comment:%d id_upost:%d created\n", comment_content, id_comment, id_post)
	db.Close()
}

func GetComments() []Models.Comment {
	var comment Models.Comment
	var comments []Models.Comment
	db := OpenDB()
	defer db.Close()
	rows, err := db.Query("SELECT * FROM comments")
	if err != nil {
		HandleError(err, "Fetching categories database.")
		return nil
	}
	for rows.Next() {
		err := rows.Scan(&comment.ID, &comment.ID_Post, &comment.Content)
		if err != nil {
			HandleError(err, "Fetching categories database.")
			return comments
		}
		comments = append(comments, comment)
	}
	return comments
}
