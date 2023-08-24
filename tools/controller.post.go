package Tools

import (
	"database/sql"
	"log"
	"time"

	Models "forum/models"
)

func CreatePost(Title, Content string, id_category, id_user int, time time.Time) {
	db := OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("INSERT INTO posts(post_title, post_content, id_category, id_user, time) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		HandleError(err, "preparing insertion of post")
		return
	}
	res, err := stmt.Exec(Title, Content, id_category, id_user, time)
	if err != nil {
		HandleError(err, "executing insertion of post")
		return
	}
	rowsAffected, _ := res.RowsAffected()
	log.Printf("%d row(s) affected\n", rowsAffected)
}

func GetPostAndStuff() []Models.PostAndStuff {
	db := OpenDB()
	defer db.Close()

	rows, err := db.Query(`
		SELECT p.id_post, p.post_title, p.post_content, u.username, u.email, c.content, p.time
		FROM posts p
		INNER JOIN users u ON p.id_user = u.id_user
		INNER JOIN categories c ON p.id_category = c.id_category
		ORDER BY p.time DESC
	`)
	if err != nil {
		HandleError(err, "Fetching posts database.")
		return nil
	}
	defer rows.Close()

	commentsMap := make(map[int][]string)

	rowsComment, err := db.Query(`SELECT id_post, comment_content FROM comments`)
	if err != nil {
		HandleError(err, "Fetching comments database.")
		return nil
	}
	defer rowsComment.Close()

	for rowsComment.Next() {
		var idPost int
		var commentContent string
		err := rowsComment.Scan(&idPost, &commentContent)
		if err != nil {
			HandleError(err, "Scanning comments.")
			continue
		}
		commentsMap[idPost] = append(commentsMap[idPost], commentContent)
	}

	var posts []Models.PostAndStuff
	for rows.Next() {
		var post Models.PostAndStuff
		var timeValue sql.NullTime
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Username, &post.User_Email, &post.Category, &timeValue)
		if err != nil {
			HandleError(err, "Scanning posts.")
			continue
		}

		if timeValue.Valid {
			post.Time = timeValue.Time
		} else {
			post.Time = time.Now()
		}

		post.Comments = commentsMap[post.ID]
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
