package Tools

import (
	"database/sql"
	"log"

	Models "forum/models"
)

func CreatePost(Title, Content string, id_category, id_user int) {
    db := OpenDB()
    defer db.Close()
    stmt, err := db.Prepare("INSERT INTO posts(post_title, post_content, id_category, id_user) VALUES (?, ?, ?, ?)")
    if err != nil {
        HandleError(err, "preparing insertion of post")
        return
    }
    res, err := stmt.Exec(Title, Content, id_category, id_user)
    if err != nil {
        HandleError(err, "executing insertion of post")
        return
    }
    rowsAffected, _ := res.RowsAffected()
    log.Printf("%d row(s) affected\n", rowsAffected)
}


func GetPostsWithUserAndCategory() []Models.PostUserCategory {
	var post Models.PostUserCategory
	var posts []Models.PostUserCategory
	db := OpenDB()
	defer db.Close()
	rows, err := db.Query(`SELECT post_title, post_content, username, email, content 
		FROM posts NATURAL JOIN users NATURAL JOIN categories`)
	if err != nil {
		HandleError(err, "Fetching posts database.")
		return nil
	}
	for rows.Next() {
		err := rows.Scan(&post.Title, &post.Content, &post.Username, &post.User_Email, &post.Category)
		if err != nil {
			HandleError(err, "Fetching users database.")
			return posts
		}
		posts = append(posts, post)
	}
	return posts
}

func ReadPost(rows *sql.Rows) []Models.Post {
	var post Models.Post
	var posts []Models.Post
	for rows.Next() {
		err := rows.Scan(&post.ID, &post.Content, &post.ID_Category, &post.ID_User)
		if err != nil {
			HandleError(err, "Scanning tables posts from db")
			return posts
		}
		posts = append(posts, post)
	}
	return posts
}
