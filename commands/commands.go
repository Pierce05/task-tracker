package commands

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"task-tracker/models"
	"task-tracker/storage"
)

func AddTask(description string) {
	tasks, _ := storage.LoadTasks()

	id := 1

	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}

	now := time.Now().Format(time.RFC3339)

	task := models.Task{
		ID:          id,
		Description: description,
		Status:      "todo",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tasks = append(tasks, task)

	storage.SaveTasks(tasks)

	fmt.Printf("Task added successfully (ID: %d)\n", id)
}

func ListTasks(filter string) {
	tasks, _ := storage.LoadTasks()

	for _, task := range tasks {

		if filter != "" && task.Status != filter {
			continue
		}

		fmt.Printf(
			"ID: %d\nDescription: %s\nStatus: %s\n\n",
			task.ID,
			task.Description,
			task.Status,
		)
	}
}

func UpdateTask(id int, description string) {
	tasks, _ := storage.LoadTasks()

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Description = description
			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)

			storage.SaveTasks(tasks)

			fmt.Println("Task updated successfully")
			return
		}
	}

	fmt.Println("Task not found")
}

func DeleteTask(id int) {
	tasks, _ := storage.LoadTasks()

	var updatedTasks []models.Task

	found := false

	for _, task := range tasks {
		if task.ID != id {
			updatedTasks = append(updatedTasks, task)
		} else {
			found = true
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	storage.SaveTasks(updatedTasks)

	fmt.Println("Task deleted successfully")
}

func MarkTask(id int, status string) {
	tasks, _ := storage.LoadTasks()

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)

			storage.SaveTasks(tasks)

			fmt.Println("Task updated successfully")
			return
		}
	}

	fmt.Println("Task not found")
}

func ParseID(value string) int {
	id, err := strconv.Atoi(value)

	if err != nil {
		fmt.Println("Invalid ID")
		os.Exit(1)
	}

	return id
}