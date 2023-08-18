package Models

import (
	"database/sql"
	"net/http"
)

type Server struct {
	DB *sql.DB
}

type Route struct {
	Path    string
	Handler http.HandlerFunc
	Method  string
}

type User struct {
	ID       int
	Email    string
	Password string
	Username string
}

type Post struct {
	ID          int
	Content     string
	ID_Category int
	ID_User     int
}

type Category struct {
	ID      int
	Content string
}

type Comment struct {
	ID      int
	ID_Post int
	Content string
}
