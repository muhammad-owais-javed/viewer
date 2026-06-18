package lib

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const NodeAPIURL = "http://localhost:3000/api"

func GetModel() ([]CarModel, error) {

	resp, err := http.Get(NodeAPIURL + "/models")
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch models: %w", err)
	}
	defer resp.Body.Close()

	var models []CarModel

	err = json.NewDecoder(resp.Body).Decode(&models)
	if err != nil {
		return nil, fmt.Errorf("Failed to decode JSON: %w", err)
	}
	return models, err
}

func GetManufacturers() ([]Manufacturer, error) {

	resp, err := http.Get(NodeAPIURL + "/manufacturers")
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch manufacturers: %w", err)
	}
	defer resp.Body.Close()

	var manufacturers []Manufacturer

	err = json.NewDecoder(resp.Body).Decode(&manufacturers)
	if err != nil {
		return nil, fmt.Errorf("Failed to decode JSON: %w", err)
	}
	return manufacturers, err
}

func GetCategories() ([]Category, error) {

	resp, err := http.Get(NodeAPIURL + "/categories")
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch categories: %w", err)
	}
	defer resp.Body.Close()

	var categories []Category

	err = json.NewDecoder(resp.Body).Decode(&categories)
	if err != nil {
		return nil, fmt.Errorf("Failed to decode JSON: %w", err)
	}
	return categories, err
}

func GetModelByID(id string) (CarModel, error) {

	resp, err := http.Get(NodeAPIURL + "/models/" + id) 
	if err != nil {
		return CarModel{}, fmt.Errorf("Failed to fetch models: %w", err)
	}
	defer resp.Body.Close()

	var car CarModel

	err = json.NewDecoder(resp.Body).Decode(&car)
	if err != nil {
		return CarModel{}, fmt.Errorf("Failed to decode JSON: %w", err)
	}
	return car, err
}
