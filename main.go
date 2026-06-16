package main

import (
	"fmt"
	"log"
	"net/http"
	"viewer/lib"
)

func main() {

	// This part is for Testing API
	cars, err := lib.GetModel()
	if err != nil {
		log.Printf("Error fetching cars: %w\n", err)
	} else {
		fmt.Printf("Success! Fetched %d cars.\n", len(cars))
		if len(cars) > 0 {
			firstCar := cars[0]
			fmt.Printf("The first car is a %d %s with a %s engine.\n", firstCar.Year, firstCar.Name, firstCar.Specifications.Engine)
		}
	}

	manufacturers, err := lib.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching cars: %w\n", err)
	} else {
		if len(manufacturers) > 0 {
			fmt.Printf("Success! Fetched %d manufactureres.\n", len(manufacturers))
			fmt.Printf("First manufacturer: %s (%s)\n", manufacturers[0].Name, manufacturers[0].Country)
		}
	}

	categories, err := lib.GetCategories()
	if err != nil {
		log.Printf("Error fetching cars: %w\n", err)
	} else {
		if len(categories) > 0 {
			fmt.Printf("Success! Fetched %d categories.\n", len(categories))
			fmt.Printf("First category: %s\n", categories[0].Name)
		}
	}

	http.HandleFunc("/", homeLander)

	port := ":8080"
	fmt.Printf("Starting server on http://localhost%s\n", port)

	err = http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}

	fmt.Println("Testing connection to Node.js API...")

}

func homeLander(w http.ResponseWriter, r *http.Request) {

	//fmt.Fprintln(w, "Fetch Car viewer API")
	http.ServeFile(w, r, "static/index.html")

}
