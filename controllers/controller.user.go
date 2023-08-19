package Controllers

import (
	"database/sql"
	"log"

	Models "forum/models"
	Tools "forum/tools"

	"golang.org/x/crypto/bcrypt"
)

func GetUsers() []Models.User {
	var user Models.User
	var users []Models.User
	db := Tools.OpenDB()
	rows, err := db.Query("SELECT * FROM users")
	if err != nil {
		Tools.HandleError(err, "Fetching users database.")
		return nil
	}
	for rows.Next() {
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username)
		if err != nil {
			Tools.HandleError(err, "Fetching users database.")
			return users
		}
		users = append(users, user)
	}
	db.Close()
	return users
}

func IfUserExist(username, email string) (Models.User, bool) {
	db := Tools.OpenDB()

	users := GetUsers()

	for _, user := range users {
		if user.Username == username || user.Email == email {
			return user, true
		}
	}
	db.Close()
	return Models.User{}, false
}

func CreateUser(email, password, username string) {
	db := Tools.OpenDB()

	stmt, err := db.Prepare("INSERT INTO users(email, password, username) values(?,?,?)")
	Tools.HandleError(err, "preparing insertion of user")
	res, err := stmt.Exec(email, password, username)
	Tools.HandleError(err, "Excecuting insertion of user")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("email:%s username:%s ; user created\n", email, username)
	db.Close()
}

func CheckCredentials(email, password string) (Models.User, bool) {
	users := GetUsers()

	var hashedPassword string

	for _, user := range users {

		hashedPassword = user.Password
		err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

		if user.Email == email && err == nil {
			return user, true
		}
	}

	return Models.User{}, false
}

// TODO: Delete very soon
func ReadUser(rows *sql.Rows) []Models.User {
	var user Models.User
	var users []Models.User
	for rows.Next() {
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username)
		Tools.HandleError(err, "Scanning tables users from db")
		users = append(users, user)
	}
	return users
}
