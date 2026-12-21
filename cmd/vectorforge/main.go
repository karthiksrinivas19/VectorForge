package main

import (
	"fmt"

	"vectorforge/internal/db"
)

func main() {
	database := db.NewDB("living things")
	fmt.Printf("Hello, %s!\n", database.Name)
	animals, error := database.CreateCollection("animals", 5)
	if error != nil {
		fmt.Print(error)
	} else {
		fmt.Printf("%s collection created in database %s",animals.Name, database.Name)
	}

}
