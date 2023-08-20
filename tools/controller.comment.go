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

func CreateComment(Content string, id_category, id_user int) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO posts(post_content, id_category, id_user) values(?,?,?)")
	if err != nil {
		HandleError(err, "preparing insertion of post")
		return
	}
	res, err := stmt.Exec(Content, id_category, id_user)
	if err != nil {
		HandleError(err, "Excecuting insertion of post")
		return
	}
	res.RowsAffected()
	log.Printf("Content:%s id_category:%d id_user:%d created\n", Content, id_category, id_user)
	db.Close()
}
