package Models

import "database/sql"

type Server struct {
	DB *sql.DB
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
