package Tools

import (
	"database/sql"
	"log"
	"time"

	Models "forum/models"

	"golang.org/x/crypto/bcrypt"
)

func GetUsers() []Models.User {
	var user Models.User
	var users []Models.User
	db := OpenDB()
	rows, err := db.Query("SELECT * FROM users")
	if err != nil {
		HandleError(err, "Fetching users database.")
		return nil
	}
	for rows.Next() {
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username)
		if err != nil {
			HandleError(err, "Fetching users database.")
			return users
		}
		users = append(users, user)
	}
	db.Close()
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
	defer db.Close()
	stmt, err := db.Prepare("INSERT INTO sessions(token, username, expiry) values(?,?,?)")
	HandleError(err, "preparing insertion of session")
	res, err := stmt.Exec(token, username, expiry)
	HandleError(err, "Excecuting insertion of an session")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("Session with token +> %s for username +> %s created and expiry in %v\n", token, username, expiry)
}

func DeleteSession(token string) {
	db := OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("delete from sessions where token=?")
	HandleError(err, "preparing delete session")
	res, err := stmt.Exec(token)
	HandleError(err, "executing delete session")
	affected, _ := res.RowsAffected()
	_ = affected
}

func IfUserExist(username, email string) (Models.User, bool) {
	db := OpenDB()

	users := GetUsers()

	for _, user := range users {
		if user.Username == username || user.Email == email {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func IfSessionExist(token string) (Models.Session, bool) {
	sessions, err := GetSessions()
	if err != nil {
		HandleError(err, "Fetching users sessions.")
		return Models.Session{}, false
	}

	for _, session := range sessions {
		if session.Token == token {
			return session, true
		}
	}
	return Models.Session{}, false
}

func CheckCredentials(email, password string) (Models.User, bool) {
	db := OpenDB()

	users := GetUsers()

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

// TODO: Delete very soon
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

func GetSessions() ([]Models.Session, error) {
	var sessions []Models.Session
	db := OpenDB()
	defer db.Close()

	rows, err := db.Query("SELECT token, username, expiry FROM sessions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var session Models.Session
		if err := rows.Scan(&session.Token, &session.Username, &session.Expiry); err != nil {
			return sessions, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}
