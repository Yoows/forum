package Tools

import (
	"database/sql"
	"net/http"
)

func InsertUserLikesPost(user_id, post_id int) {
	db := OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("INSERT INTO user_likes_post(user_id, post_id) VALUES (?, ?)")
	if err != nil {
		HandleError(err, "preparing insertion of likes on a post")
		return
	}
	res, err := stmt.Exec(user_id, post_id)
	if err != nil {
		HandleError(err, "executing insertion of likes on a post")
		return
	}
	_, _ = res.RowsAffected()
}

func UserAlreadyLikedPost(user_id, post_id int) bool {
	db := OpenDB()
	defer db.Close()
	// Check if the user has already liked the post
	var exists int
	err := db.QueryRow("SELECT COUNT(*) FROM user_likes_post WHERE user_id = ? AND post_id = ?", user_id, post_id).Scan(&exists)
	if err != nil {
		HandleError(err, "Checking if the user has already liked the post")
	}
	if exists > 0 {
		return true
	}

	return false
}

func PostLike(db *sql.DB, w http.ResponseWriter, postID int) {
	// Mise à jour du compteur de "likes" dans la base de données
	_, err := db.Exec("UPDATE posts SET likes = likes + 1 WHERE id_post = ?", postID)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func PostUnLike(db *sql.DB, w http.ResponseWriter, postID int) {
	// Mise à jour du compteur de "likes" dans la base de données
	_, err := db.Exec("UPDATE posts SET likes = likes - 1 WHERE id_post = ?", postID)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
