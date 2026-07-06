package main

import (
	"log"
	"net/http"
)

func HomePageHandler(writer http.ResponseWriter, request *http.Request) {
	http.ServeFile(writer, request, "index.html")
}

func LoginHandler(writer http.ResponseWriter, request *http.Request) {
	http.ServeFile(writer, request, "login.html")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", HomePageHandler)
	mux.HandleFunc("/login", LoginHandler)

	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	log.Println("Server is running on http://localhost:5500")
	http.ListenAndServe(":5500", mux)
}
