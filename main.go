package main

import (
	"log"

	"github.com/kilarusravankumar/proflog/internal/server"
)

func main() {
	_server := server.NewHttpServer("localhost:8080")
	log.Default().Println("starting server on port 8080 .... ")
	log.Fatalln(_server.ListenAndServe())
}
