package Tools

import (
	"fmt"
	"html/template"
	"net/http"

	Models "forum/models"
)

const Port = ":8080"

var Routes = []Models.Route{
	{Path: "/signin", Handler: SigninHandler, Method: "POST"},
	{Path: "/signup", Handler: SignupHandler, Method: "POST"},
	// {Path: "/welcome", Handler: Tools.WelcomeHandler, Method: "GET"},
}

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

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "signin", nil)
	if r.URL.Path != "/signin" {
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		user, ok := CheckCredentials(email, password)

		if ok {
			fmt.Fprintf(w, "<script>alert('%s logged.')</script>", user.Username)
		} else {
			fmt.Fprintf(w, "<script>alert('Woops! Email Or password is incorrect.')</script>")
		}
	}
}

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "signup", nil)
	if r.URL.Path != "/signup" {
		return
	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confPassword := r.FormValue("cpassword")

		if password != confPassword {
			fmt.Fprintf(w, "<script>alert('Woops! Password is different.')</script>")
			return
		}

		_, ok := IfUserExist(username, email)
		if ok {
			fmt.Fprintf(w, "<script>alert('Woops! Email Or password already exists.')</script>")
			return
		}

		CreateUser(email, password, username)
		fmt.Fprintf(w, "<script>alert('Good! Registration succesffully made.')</script>")
	}
}
