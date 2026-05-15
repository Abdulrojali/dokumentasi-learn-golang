package main

import (
	userHandler "crud/internal/handler"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/test", userHandler.HandlerUser)
	fmt.Println("server run in http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
