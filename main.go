package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"viewer/lib"
)

type UserEvent struct {
	CarID  int    `json:"carId"`
	Action string `json:"action"`
}

var eventChannel = make(chan UserEvent, 100) // 100 means a buffered channel can hold up to 100 events at a time

// Mux (Mutual Exclusion lock), we are using it to avoid race condition
var (
	categoryClicks = make(map[int]int)
	clicksMutex    sync.Mutex
)

func eventWorker() {
	for event := range eventChannel {
		cars, err := lib.GetModel()
		if err == nil {
			for _, car := range cars {
				if car.ID == event.CarID {
					clicksMutex.Lock()
					categoryClicks[car.CategoryID]++
					clicksMutex.Unlock()
					break
				}
			}
		}
		time.Sleep(1 * time.Second)
		fmt.Printf("[Async Event Processed] Action: '%s' on Car ID: %d\n", event.Action, event.CarID)
	}
}

func main() {

	go eventWorker()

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

	http.HandleFunc("/api/events", eventsHandler)

	http.HandleFunc("/api/recommendations", recommendationsHandler)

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

func serveError500(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	http.ServeFile(w, r, "static/500.html")
}

func homeLander(w http.ResponseWriter, r *http.Request) {

	//fmt.Fprintln(w, "Fetch Car viewer API")
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		http.ServeFile(w, r, "static/404.html")
		return
	}
	http.ServeFile(w, r, "static/index.html")

}

func carsHandler(w http.ResponseWriter, r *http.Request) {
	cars, err := lib.GetModel()
	if err != nil {
		serveError500(w, r)
		//http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
		return
	}
	// filter by category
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
	//filter by manufacturer
	manufacturer := r.URL.Query().Get("manufacturer")
	manufacturers, err := lib.GetManufacturers()
	if err != nil {
		http.Error(w, "Failed to fetch manufacturers", http.StatusInternalServerError)
		return
	}
	manufacturerID := 0
	for _, mfg := range manufacturers {
		if mfg.Name == manufacturer {
			manufacturerID = mfg.ID
		}
	}
	if manufacturer != "" {
		var filtered []lib.CarModel
		for _, car := range cars {
			if car.ManufacturerID == manufacturerID {
				filtered = append(filtered, car)
			}
		}
		cars = filtered
	}
	// filter by engine type
	engineType := r.URL.Query().Get("engine")
	if engineType != "" {
		var filtered []lib.CarModel
		for _, car := range cars {
			parts := strings.Split(car.Specifications.Engine, " ")
			if len(parts) >= 2 && parts[1] == engineType {
				filtered = append(filtered, car)
			}
		}
		cars = filtered
	}
	// filter by year
	year := r.URL.Query().Get("year")
	if year != "" {
		yearInt, _ := strconv.Atoi(year)
		var filtered []lib.CarModel
		for _, car := range cars {
			if car.Year == yearInt {
				filtered = append(filtered, car)
			}
		}
		cars = filtered
	}
	// filter by drivetrain
	drivetrain := r.URL.Query().Get("drivetrain")
	if drivetrain != "" {
		var filtered []lib.CarModel
		for _, car := range cars {
			if car.Specifications.Drivetrain == drivetrain {
				filtered = append(filtered, car)
			}
		}
		cars = filtered
	}
	// filter by engine volume
	volumeMin := r.URL.Query().Get("volumeMin")
	volumeMax := r.URL.Query().Get("volumeMax")

	if volumeMin != "" || volumeMax != "" {
		var filtered []lib.CarModel
		for _, car := range cars {
			parts := strings.Split(car.Specifications.Engine, " ")
			if len(parts) >= 1 {
				volumeStr := strings.TrimSuffix(parts[0], "L")
				volume, err := strconv.ParseFloat(volumeStr, 64)
				if err != nil {
					continue
				}
				if volumeMin != "" {
					min, _ := strconv.ParseFloat(volumeMin, 64)
					if volume < min {
						continue
					}
				}
				if volumeMax != "" {
					max, _ := strconv.ParseFloat(volumeMax, 64)
					if volume > max {
						continue
					}
				}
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

func eventsHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var event UserEvent
	err := json.NewDecoder(r.Body).Decode(&event)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Passing the event to the next channel
	eventChannel <- event

	// for informting frontend that we recieved and accepted the request succesfully
	w.WriteHeader(http.StatusAccepted)
}

func recommendationsHandler(w http.ResponseWriter, r *http.Request) {

	clicksMutex.Lock()

	// Finding the most clicked category
	bestCategory := -1
	maxClicks := 0
	for catID, clicks := range categoryClicks {
		if clicks > maxClicks {
			maxClicks = clicks
			bestCategory = catID
		}
	}

	clicksMutex.Unlock()

	var recommendedCars []lib.CarModel
	if bestCategory != -1 {
		cars, err := lib.GetModel()
		if err == nil {
			for _, car := range cars {
				if car.CategoryID == bestCategory {
					recommendedCars = append(recommendedCars, car)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recommendedCars)
}
