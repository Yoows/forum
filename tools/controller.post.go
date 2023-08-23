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

func GetPostsWithUserAndCategory() []Models.PostUserCategory {
	var post Models.PostUserCategory
	var posts []Models.PostUserCategory
	db := OpenDB()
	defer db.Close()
	rows, err := db.Query(`SELECT post_title, post_content, username, email, content , time
		FROM posts NATURAL JOIN users NATURAL JOIN categories ORDER BY time DESC`)
	if err != nil {
		HandleError(err, "Fetching posts database.")
		return nil
	}
	for rows.Next() {
		var timeValue sql.NullTime // Utilisez sql.NullTime pour gérer les valeurs NULL
		err := rows.Scan(&post.Title, &post.Content, &post.Username, &post.User_Email, &post.Category, &timeValue)
		if err != nil {
			HandleError(err, "Fetching users database.")
			return posts
		}
		
		// Vérifiez si la valeur n'est pas NULL avant de l'utiliser
		if timeValue.Valid {
			post.Time = timeValue.Time
		} else {
			// La valeur est NULL, vous pouvez assigner time.Time{} ou une autre valeur par défaut
			post.Time = time.Time{}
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
