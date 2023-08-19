package Controllers

import (
	"database/sql"

	Models "forum/models"
	Tools "forum/tools"
)

func ReadComment(rows *sql.Rows) []Models.Comment {
	var comment Models.Comment
	var comments []Models.Comment
	for rows.Next() {
		err := rows.Scan(&comment.ID, &comment.Content)
		Tools.HandleError(err, "Scanning tables comments from db")
		comments = append(comments, comment)
	}
	return comments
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
