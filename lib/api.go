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
