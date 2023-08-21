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

const (
	sessionCookieName = "session_forum_token"
	sessionDuration   = 900 * time.Second // 15 minutes
)

var Routes = []Models.Route{
	{Path: "/", Handler: IndexHandler, Method: "GET"},
	{Path: "/signin", Handler: SigninHandler, Method: "POST"},
	{Path: "/signup", Handler: SignupHandler, Method: "POST"},
	{Path: "/welcome", Handler: WelcomeHandler, Method: "GET"},
	{Path: "/about", Handler: AboutHandler, Method: "GET"},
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

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	// Catch the cookie sent by login handler
	c, err := r.Cookie(sessionCookieName)
	if err == nil {
		sessionToken := c.Value
		userSession, exists := IfSessionExist(sessionToken)
		if exists && !IsExpired(userSession.Expiry) {
			// Display navbar connected if the session is valid
			data := Models.DataForHtml{
				Session: userSession,
				Lambda:  nil,
			}
			RenderTemplate(w, "about", data)
			return
		}
	}

	// If there's no valid session or no cookie, display nav bar disconected
	data := Models.DataForHtml{
		Session: Models.Session{},
		Lambda:  nil,
	}
	RenderTemplate(w, "about", data)
}

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		user, ok := CheckCredentials(email, password)
		if !ok {
			fmt.Fprintf(w, "<script>alert('Woops! Email Or password is incorrect.')</script>")
			w.WriteHeader(http.StatusUnauthorized)
			RenderTemplate(w, "signin", nil)
			return
		}

		sessionToken := uuid.Must(uuid.NewV4()).String()
		expiresAt := time.Now().Add(sessionDuration)

		// Check if an user already have a session. If it is the case it deletes the ancient session and creates a new.
		// We cannot have two differents session on our forum -> audit
		session, checkSession := UserHasAlreadyASession(user.Username)
		if checkSession {
			DeleteSession(session.Token)
			CreateSession(sessionToken, user.Username, expiresAt)
		} else {
			CreateSession(sessionToken, user.Username, expiresAt)
		}

		http.SetCookie(w, &http.Cookie{
			Name:    sessionCookieName,
			Value:   sessionToken,
			Expires: expiresAt,
		})

		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
	} else {
		RenderTemplate(w, "signin", nil)
	}
}

func WelcomeHandler(w http.ResponseWriter, r *http.Request) {
	// catch the cookie sent by login handler
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		if err == http.ErrNoCookie {
			// If the cookie is not set, return an unauthorized status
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
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if IsExpired(userSession.Expiry) {
		DeleteSession(userSession.Token)
		w.WriteHeader(http.StatusUnauthorized)
		// TODO redirect to sign in page
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	data := Models.DataForHtml{
		Session: userSession,
		Lambda:  nil,
	}

	RenderTemplate(w, "welcome", data)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// Catch the cookie sent by login handler
	c, err := r.Cookie(sessionCookieName)
	if err == nil {
		sessionToken := c.Value
		userSession, exists := IfSessionExist(sessionToken)
		if exists && !IsExpired(userSession.Expiry) {
			// Display navbar connected if the session is valid
			posts := GetPostsWithUserAndCategory()
			data := Models.DataForHtml{
				Session: userSession,
				Lambda:  posts,
			}
			RenderTemplate(w, "index", data)
			return
		}
	}

	// If there's no valid session or no cookie, display nav bar disconected
	posts := GetPostsWithUserAndCategory()
	data := Models.DataForHtml{
		Session: Models.Session{},
		Lambda:  posts,
	}
	RenderTemplate(w, "index", data)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		if err == http.ErrNoCookie {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	sessionToken := c.Value

	DeleteSession(sessionToken)

	// We need to let the client know that the cookie is expired In the response, we set the session token to an empty
	http.SetCookie(w, &http.Cookie{
		Name:    sessionCookieName,
		Value:   "",
		Expires: time.Now(),
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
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
		if err != nil {
			HandleError(err, "hasign password using bcrypt")
			return
		}

		CreateUser(email, string(hashedPassword), username)
		fmt.Fprintf(w, "<script>alert('Good! Registration succesffully made.')</script>")
	}
}
