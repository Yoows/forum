package Tools

import (
	"database/sql"
	"log"
	"time"

	Models "forum/models"

	"golang.org/x/crypto/bcrypt"
)

func ReadUser(rows *sql.Rows) []Models.User {
	var user Models.User
	var users []Models.User
	for rows.Next() {
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username)
		HandleError(err, "Scanning tables users from db")
		users = append(users, user)
	}
	return users
}

func CreateUser(email, password, username string) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO users(email, password, username) values(?,?,?)")
	HandleError(err, "preparing insertion of user")
	res, err := stmt.Exec(email, password, username)
	HandleError(err, "Excecuting insertion of user")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("email:%s username:%s ; user created\n", email, username)
	db.Close()
}

func CreateSession(token, username string, expiry time.Time) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO sessions(token, username, expiry) values(?,?,?)")
	HandleError(err, "preparing insertion of session")
	res, err := stmt.Exec(token, username, expiry)
	HandleError(err, "Excecuting insertion of an session")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("Session with token +> %s for username +> %s created and expiry in %v\n", token, username, expiry)
	db.Close()
}

func IfUserExist(username, email string) (Models.User, bool) {
	db := OpenDB()

	rowsUsers, err := db.Query("SELECT * FROM users")
	HandleError(err, "querying from users")

	var user Models.User
	users := ReadDatabase(db, rowsUsers, user).([]Models.User)

	for _, user := range users {
		if user.Username == username || user.Email == email {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func CheckCredentials(email, password string) (Models.User, bool) {
	db := OpenDB()

	rowsUsers, err := db.Query("SELECT * FROM users")
	HandleError(err, "querying from users")

	var user Models.User
	users := ReadDatabase(db, rowsUsers, user).([]Models.User)

	var hashedPassword string

	for _, user := range users {

		hashedPassword = user.Password
		err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

		if user.Email == email && err == nil {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func IfSessionExist(sessionToken, password string) (Models.User, bool) {
	db := OpenDB()

	rowsSessions, err := db.Query("SELECT * FROM sessions")
	HandleError(err, "querying from sessions")

	var session Models.User
	users := ReadDatabase(db, rowsUsers, user).([]Models.User)

	var hashedPassword string

	for _, user := range users {

		hashedPassword = user.Password
		err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

		if user.Email == email && err == nil {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func ReadSession(rows *sql.Rows) []Models.Session {
	var session Models.Session
	var sessions []Models.Session
	for rows.Next() {
		err := rows.Scan(&session.Token, &session.Email, &user.Password, &user.Username)
		HandleError(err, "Scanning tables users from db")
		users = append(users, user)
	}
	return users
}
