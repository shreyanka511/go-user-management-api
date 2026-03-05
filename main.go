package main

import (
	"fmt"
	"net/http"
	"example/routes"
)

func main() {

	routes.SetupRoutes()

	fmt.Println("Server running on port 9090")

	http.ListenAndServe(":9090", nil)
}