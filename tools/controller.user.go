package Tools

import (
	"database/sql"
	"log"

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
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Username, &user.Image)
		if err != nil {
			HandleError(err, "Fetching users database.")
			return users
		}
		users = append(users, user)
	}
	db.Close()
	return users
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

func CreateUser(email, password, username string, image interface{}) {
	db := OpenDB()

	stmt, err := db.Prepare("INSERT INTO users(email, password, username,image) values(?,?,?,?)")
	if err != nil {
		HandleError(err, "preparing insertion of user")
		return
	}
	res, err := stmt.Exec(email, password, username, image)
	if err != nil {
		HandleError(err, "Excecuting insertion of user")
		return
	}
	res.RowsAffected()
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
		if err != nil {
			HandleError(err, "Scanning tables users from db")
			return users
		}
		users = append(users, user)
	}
	return users
}
