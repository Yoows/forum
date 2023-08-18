package Tools

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	Models "forum/models"

	"github.com/gofrs/uuid"
	"golang.org/x/crypto/bcrypt"
)

const Port = ":8080"

var Routes = []Models.Route{
	{Path: "/", Handler: IndexHandler, Method: "GET"},
	{Path: "/signin", Handler: SigninHandler, Method: "POST"},
	{Path: "/signup", Handler: SignupHandler, Method: "POST"},
	{Path: "/welcome", Handler: WelcomeHandler, Method: "GET"},
	{Path: "/logout", Handler: LogoutHandler},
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
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "<script>alert('Woops! Email Or password is incorrect.')</script>")
		}

		// Create a new random session token for the users who is logging
		sessionToken := uuid.Must(uuid.NewV4()).String()
		expiresAt := time.Now().Add(900 * time.Second)

		CreateSession(sessionToken, user.Username, expiresAt)

		// Finally, we set the client cookie for "session_token" as the session token we just generated
		// we also set an expiry time of 900 seconds
		http.SetCookie(w, &http.Cookie{
			Name:    "session_forum_token",
			Value:   sessionToken,
			Expires: expiresAt,
		})

		http.Redirect(w, r, "/welcome", 200)
	}
}

func WelcomeHandler(w http.ResponseWriter, r *http.Request) {
	// try catch an cookie if sent
	c, err := r.Cookie("session_forum_token")
	_ = c
	if err != nil {
		if err == http.ErrNoCookie {
			// mean than an cookies wasn't set in this case send unauthorized status (no welcoma page for the user)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// For any other type of error, return a bad request status
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	sessionToken := c.Value
	userSession, exists := IfSessionExist(sessionToken)

	if !exists {
		// If the session token is not present in database
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if isExpired(userSession.Expiry) {
		// TODO: add action to delete session in the database
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Finally, return the page after login/logout
	RenderTemplate(w, "welcome", userSession)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "index", nil)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		return
	}
	sessionToken := c.Value
	_ = sessionToken

	// TODO: add action to delete session in the database

	// We need to let the client know that the cookie is expired
	// In the response, we set the session token to an empty
	// value and set its expiry as the current time
	http.SetCookie(w, &http.Cookie{
		Name:    "session_forum_token",
		Value:   "",
		Expires: time.Now(),
	})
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
			fmt.Fprintf(w, "<script>alert('Woops! Email Or username already exists.')</script>")
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		HandleError(err, "hasign password using bcrypt")

		CreateUser(email, string(hashedPassword), username)
		fmt.Fprintf(w, "<script>alert('Good! Registration succesffully made.')</script>")
	}
}
