package main

import (
	"fmt"

	"vectorforge/internal/db"
)

func main() {
	database := db.NewDB("living things")
	fmt.Printf("Hello, %s!\n", database.Name)
	animals, error := database.CreateCollection("animals", 5)
	id, err := animals.Insert("cat", []float64{0.9, 0.1, 0.0,0.2, 0.9}, map[string]string{"kind": "omnivores"})
	fmt.Println(id, err)   
	if error != nil {
		fmt.Print(error)
	} else {
		fmt.Printf("%s collection created in database %s",animals.Name, database.Name)
	}

}
