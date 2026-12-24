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
	id2, err:= animals.Insert("dog",[]float64{0.3, 0.4, 0.1,1.2, 1.9},map[string]string{"kind": "omnivores"})
	id3, err := animals.Insert("cow", []float64{0.1, 0.2, 0.3, 0.4, 0.5}, map[string]string{"kind": "herbivores"})
	id4, err := animals.Insert("lion", []float64{0.9, 0.8, 0.7, 0.6, 0.5}, map[string]string{"kind": "carnivores"})
	id5, err := animals.Insert("tiger", []float64{0.8, 0.7, 0.6, 0.5, 0.4}, map[string]string{"kind": "carnivores"})
	fmt.Println(id2, err)
	fmt.Println(id3, err)
	fmt.Println(id4, err)
	fmt.Println(id5, err)
	//call the topksearch function to find the top 3 most similar vectors to the query vector
	scorecards, err := animals.TopkSearch([]float64{0.9, 0.1, 0.0, 0.2, 0.9}, 3)
	filteredScorecards, errorxx := animals.TopkSearchFiltered([]float64{0.9, 0.1, 0.0, 0.2, 0.9}, 3, map[string]string {"kind":"carnivores"})
	if errorxx != nil {
		fmt.Println(errorxx)
	}else {
		fmt.Println("Top 3 most similar vectors to the query vector with filter:")
		for _, scorecard := range filteredScorecards {
			fmt.Printf("ID: %s, Score: %f\n", scorecard.ID, scorecard.Score)
		}
	}

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Top 3 most similar vectors to the query vector:")
		for _, scorecard := range scorecards {
			fmt.Printf("ID: %s, Score: %f\n", scorecard.ID, scorecard.Score)
		}}
	fmt.Println(id, err)
	cat,err1 := animals.GetVector("cat")  
	if error != nil {
		fmt.Print(error)
	} else {
		fmt.Printf("%s collection created in database %s",animals.Name, database.Name)
	}
	if err1 != nil {
		fmt.Print(err1)
	} else{
		fmt.Println(cat.Values)
		fmt.Println(cat.Metadata)
	}
	collections := database.ListCollection()
	fmt.Println("Collections in database:")
	for _, collection := range collections {
		fmt.Println(collection)
	}
	err2 := database.DeleteCollection("animals")
	if err2 != nil {
		fmt.Print(err2)
	} else {
		fmt.Println("Collection deleted successfully")
	}
	collection, errorx := database.GetCollection("animals")
	if errorx == nil {
		fmt.Printf("Collection %s exists in database %s\n", collection.Name, database.Name)
	} else {
		fmt.Println("Collection does not exist")
	}

}
