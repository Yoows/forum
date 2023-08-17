package main

import (
	"log"
	"net/http"

	Tools "forum/tools"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	http.HandleFunc("/", Tools.LoginHandler)
	http.HandleFunc("/register", Tools.RegisterHandler)
	/*******************/
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./views/static/css/"))))
	/*******************/
	log.Println("Server started and listenning on port", Tools.Port)
	log.Println("http://localhost" + Tools.Port)
	log.Fatal(http.ListenAndServe(Tools.Port, nil))
}
