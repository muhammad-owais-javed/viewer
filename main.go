package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"viewer/lib"
)

type UserEvent struct {
	CarID  int    `json:"carId"`
	Action string `json:"action"`
}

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
	http.HandleFunc("/api/cars", carsHandler)
	http.HandleFunc("/api/manufacturers", manufacturersHandler)
	http.HandleFunc("/api/categories", categoriesHandler)

	imageHandler := http.FileServer(http.Dir("api/img"))
	http.Handle("/img/", http.StripPrefix("/img/", imageHandler))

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

func carsHandler(w http.ResponseWriter, r *http.Request) {
    cars, err := lib.GetModel()
    if err != nil {
        http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
        return
    }
    
    category := r.URL.Query().Get("category")
    fmt.Println("category filter:", category)

    categories, err := lib.GetCategories()
    if err != nil {
        http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
        return
    }
    categoryID := 0
    for _, cat := range categories {
        if cat.Name == category {
            categoryID = cat.ID
        }
    }
    fmt.Println("category ID found:", categoryID)
	if category != "" {
		var filtered []lib.CarModel
		for _, car := range cars {
			if car.CategoryID == categoryID {
				filtered = append(filtered, car)
			}
		}
		cars = filtered
	}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(cars)
}

func manufacturersHandler(w http.ResponseWriter, r *http.Request) {
	manufacturers, err := lib.GetManufacturers()
	if err != nil {
		http.Error(w, "Failed to fetch manufacturers", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(manufacturers)

}

func categoriesHandler(w http.ResponseWriter, r *http.Request) {
	categories, err := lib.GetCategories()
	if err != nil {
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)

}
