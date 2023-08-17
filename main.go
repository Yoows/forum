package main

import (
	"database/sql"
	"log"
	"net/http"

	Models "forum/models"
	Tools "forum/tools"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	http.HandleFunc("/", LoginHandler)
	http.HandleFunc("/register", RegisterHandler)
	/*******************/
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./views/static/css/"))))
	/*******************/
	log.Println("Server started and listenning on port", Tools.Port)
	log.Println("http://localhost" + Tools.Port)
	log.Fatal(http.ListenAndServe(Tools.Port, nil))
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	Tools.RenderTemplate(w, "login", nil)
	if r.URL.Path != "/" {
		return
	}

	username := ""
	email := r.FormValue("email")
	password := r.FormValue("password")

	user, ok := CheckCredentials(username, email, password)

	if ok {
		log.Println(user.Username, "logged in.")
	} else {
		log.Println("Email or password incorrect !")
	}
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	Tools.RenderTemplate(w, "register", nil)
	if r.URL.Path != "/register" {
		return
	}

	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	confPassword := r.FormValue("cpassword")

	if password != confPassword {
		log.Println("Passwords different")
		return
	}

	_, ok := CheckCredentials(username, email, password)
	if ok {
		log.Println("Email or username already exist")
		return
	}

	if username != "" && email != "" {
		Tools.CreateUser(email, password, username, OpenDB())
		log.Println("User created")
	}
}

func CheckCredentials(username, email, password string) (Models.User, bool) {
	db := OpenDB()

	rowsUsers, err := db.Query("SELECT * FROM users")
	Tools.HandleError(err, "querying from users")

	var user Models.User
	users := Tools.ReadDatabase(db, rowsUsers, user).([]Models.User)

	for _, user := range users {
		if user.Username == username || user.Email == email {
			log.Println("in")
			return user, true
		}
	}
	return Models.User{}, false
}

func OpenDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	return db
}
