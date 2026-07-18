package data

import (
	"encoding/json"
	"expense-app/models"
	"os"
)

func SaveSetting(s models.Settings) error {
	file, err := os.Create("settings.json")
	if err != nil {
		return err
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(s)
}
func LoadSetting() (models.Settings, error) {
	var s models.Settings
	file, err := os.Open("settings.json")
	if err != nil {
		return s, err
	}
	defer file.Close()
	err = json.NewDecoder(file).Decode(&s)
	return s, err
}

/*func SaveLanguage(language string) error {
	return os.WriteFile(
		"language.txt",
		[]byte(language),
		0644,
	)
}

func LoadLanguage() string {
	data, err := os.ReadFile("language.txt")
	if err != nil {
		return "en"
	}
	return string(data)
}*/
