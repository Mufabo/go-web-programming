// Exercise 3.1: New Tables
//
// Run with:  go run .   (creates database.db and its tables, then exits)
// Test with: go test
//
// You do not need to change this file. Write your solution in db.go.
package main

import (
	"log"
)

func main() {
	db, err := openDatabase("database.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("The tables were created in database.db. Inspect them with: sqlite3 database.db .schema")
}
