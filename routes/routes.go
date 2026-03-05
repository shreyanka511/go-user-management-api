package routes

import (
	"net/http"
	"example/handlers"
)

func SetupRoutes() {

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetUsers(w, r)
		}

		if r.Method == http.MethodPost {
			handlers.CreateUser(w, r)
		}

	})

	http.HandleFunc("/users/", handlers.GetUser)
}