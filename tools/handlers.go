package Tools

import (
	"html/template"
	"log"
	"net/http"
)

const Port = ":8080"

// Load HTML templates
var templates = template.Must(template.ParseGlob("./views/templates/*.html"))

// RenderTemplate renders the specified template with the given data
func RenderTemplate(w http.ResponseWriter, tmpl string, i interface{}) {
	htmlFile := tmpl + ".html"
	err := templates.ExecuteTemplate(w, htmlFile, i)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "login", nil)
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
	RenderTemplate(w, "register", nil)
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
		CreateUser(email, password, username, OpenDB())
		log.Println("User created")
	}
}
