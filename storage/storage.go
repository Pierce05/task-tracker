package storage

import (
	"encoding/json"
	"os"
	"task-tracker/models"
)

const FileName = "tasks.json"

func EnsureFileExists() error {
	_, err := os.Stat(FileName)

	if os.IsNotExist(err) {
		file, err := os.Create(FileName)
		if err != nil {
			return err
		}
		defer file.Close()

		file.Write([]byte("[]"))
	}

	return nil
}

func LoadTasks() ([]models.Task, error) {
	err := EnsureFileExists()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(FileName)
	if err != nil {
		return nil, err
	}

	var tasks []models.Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func SaveTasks(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(FileName, data, 0644)
}