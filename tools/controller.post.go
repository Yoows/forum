package Tools

import (
	"database/sql"
	"time"

	Models "forum/models"
)

func CreatePost(Title, Content, uuid string, id_user int, time time.Time) {
	db := OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("INSERT INTO posts(post_title, post_content, uuid_post_categories, id_user, time) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		HandleError(err, "preparing insertion of post")
		return
	}
	res, err := stmt.Exec(Title, Content, uuid, id_user, time)
	if err != nil {
		HandleError(err, "executing insertion of post")
		return
	}
	_, _ = res.RowsAffected()
}

func GetPostAndStuff() ([]Models.PostAndStuff, error) {
	db := OpenDB()
	defer db.Close()

	rows, err := db.Query(`
	SELECT p.id_post, p.post_title, p.post_content, u.username, u.email, p.uuid_post_categories, p.time
	FROM posts p
	INNER JOIN users u ON p.id_user = u.id_user
	ORDER BY p.time DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	commentsMap := make(map[int][]string)
	rowsComment, err := db.Query(`SELECT id_post, comment_content FROM comments`)
	if err != nil {
		return nil, err
	}
	defer rowsComment.Close()

	for rowsComment.Next() {
		var idPost int
		var commentContent string
		err := rowsComment.Scan(&idPost, &commentContent)
		if err != nil {
			return nil, err
		}
		commentsMap[idPost] = append(commentsMap[idPost], commentContent)
	}

	var posts []Models.PostAndStuff
	for rows.Next() {
		var post Models.PostAndStuff
		var timeValue sql.NullTime
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Username, &post.User_Email, &post.Uuid_Categories, &timeValue)
		if err != nil {
			return nil, err
		}

		if timeValue.Valid {
			post.Time = timeValue.Time
		} else {
			post.Time = time.Now()
		}

		post.Comments = commentsMap[post.ID]

		categories := GetCategoriesPost(post.Uuid_Categories)
		post.Categories = categories

		posts = append(posts, post)
	}

	return posts, nil
}

func GetCategoriesPost(uuid string) []string {
	db := OpenDB()
	defer db.Close()

	categories := []string{}

	categoryRows, err := db.Query("SELECT id_category FROM post_categories WHERE uuid_post_categories = ?", uuid)
	if err != nil {
		HandleError(err, "Fetching categories from database.")
		return categories
	}
	defer categoryRows.Close()

	for categoryRows.Next() {
		var category int
		if err := categoryRows.Scan(&category); err != nil {
			HandleError(err, "Scanning categories from database.")
			return categories
		}

		var formattedCategory string
		err := db.QueryRow("SELECT content FROM categories WHERE id_category = ?", category).Scan(&formattedCategory)
		if err != nil {
			HandleError(err, "Fetching formatted category content from database.")
			continue
		}

		categories = append(categories, formattedCategory)
	}

	return categories
}
