package main

import (
	"log"
	"os"

	"YandTODO/pkg/db"
	"YandTODO/pkg/server"
)

const defaultDBFile = "scheduler.db"
const defaultPort = "7540"

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = defaultDBFile
	}
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}
	password := os.Getenv("TODO_PASSWORD")

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := server.Run(port, password); err != nil {
		log.Println(err)
	}
}
