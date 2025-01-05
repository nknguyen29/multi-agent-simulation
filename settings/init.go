package settings

import (
	"encoding/json"
	"fmt"
	"os"
)

var Setting Settings

type Agents struct {
	InitialNumber    int `json:"initialNumber"`
	DrunkennessMalus int `json:"drunkennessMalus"`
}

type Settings struct {
	Agents Agents `json:"agents"`
}

func init() {
	settingsData, err := os.ReadFile("settings/settings.json")
	if err != nil {
		fmt.Println("Error reading settings.json:", err)
		os.Exit(1)
	}

	err = json.Unmarshal(settingsData, &Setting)
	if err != nil {
		fmt.Println("Error unmarshalling settings.json:", err)
		os.Exit(1)
	}
}
