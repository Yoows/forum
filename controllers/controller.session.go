package Controllers

import (
	"log"
	"time"

	Models "forum/models"
	Tools "forum/tools"
)

func GetSessions() ([]Models.Session, error) {
	var sessions []Models.Session
	db := Tools.OpenDB()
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

func IfSessionExist(token string) (Models.Session, bool) {
	sessions, err := GetSessions()
	if err != nil {
		Tools.HandleError(err, "Fetching users sessions.")
		return Models.Session{}, false
	}

	for _, session := range sessions {
		if session.Token == token {
			return session, true
		}
	}
	return Models.Session{}, false
}

func CreateSession(token, username string, expiry time.Time) {
	db := Tools.OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("INSERT INTO sessions(token, username, expiry) values(?,?,?)")
	Tools.HandleError(err, "preparing insertion of session")
	res, err := stmt.Exec(token, username, expiry)
	Tools.HandleError(err, "Excecuting insertion of an session")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("Session with token +> %s for username +> %s created and expiry in %v\n", token, username, expiry)
}

func DeleteSession(token string) {
	db := Tools.OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("delete from sessions where token=?")
	Tools.HandleError(err, "preparing delete session")
	res, err := stmt.Exec(token)
	Tools.HandleError(err, "executing delete session")
	affected, _ := res.RowsAffected()
	_ = affected
}

func UpdateSession(token string, newExpiry time.Time) {
	db := Tools.OpenDB()
	defer db.Close()
	stmt, err := db.Prepare("UPDATE sessions set expiry=? where token=?")
	Tools.HandleError(err, "preparing update session")
	res, err := stmt.Exec(newExpiry, token)
	Tools.HandleError(err, "executing update session")
	affected, _ := res.RowsAffected()
	_ = affected
}
