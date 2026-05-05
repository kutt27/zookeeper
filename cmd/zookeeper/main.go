package main

import (
	"net/http"
	// "fmt"
	"log"
	"zookeeper/internal/api"
)

func main() {
	router := api.NewRouter();

	log.Println("Server starting on 8080");
	err := http.ListenAndServe(":8080", router);
	if err != nil {
		log.Fatal(err)
	}
}
