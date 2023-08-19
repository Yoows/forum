package Tools

import (
	"database/sql"
	"log"

	Models "forum/models"
)

// func GetPosts() []Models.Post {
// 	db := OpenDB()

// 	db.Close()
// }

func CreatePost(Content string, id_category, id_user int) {
	db := OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("INSERT INTO posts(post_content, id_category, id_user) values(?,?,?)")
	HandleError(err, "preparing insertion of post")
	res, err := stmt.Exec(Content, id_category, id_user)
	HandleError(err, "Excecuting insertion of post")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("Content:%s id_category:%d id_user:%d created\n", Content, id_category, id_user)
}

func ReadPost(rows *sql.Rows) []Models.Post {
	var post Models.Post
	var posts []Models.Post
	for rows.Next() {
		err := rows.Scan(&post.ID, &post.Content, &post.ID_Category, &post.ID_User)
		HandleError(err, "Scanning tables posts from db")
		posts = append(posts, post)
	}
	return posts
}
