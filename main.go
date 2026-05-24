package main

import (
	"fmt"
	"os"

	"task-tracker/commands"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("No command provided")
		return
	}

	command := os.Args[1]

	switch command {

	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Provide task description")
			return
		}

		commands.AddTask(os.Args[2])

	case "list":

		if len(os.Args) == 3 {
			commands.ListTasks(os.Args[2])
		} else {
			commands.ListTasks("")
		}

	case "update":
		if len(os.Args) < 4 {
			fmt.Println("Provide ID and description")
			return
		}

		id := commands.ParseID(os.Args[2])

		commands.UpdateTask(id, os.Args[3])

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Provide task ID")
			return
		}

		id := commands.ParseID(os.Args[2])

		commands.DeleteTask(id)

	case "mark-in-progress":
		id := commands.ParseID(os.Args[2])
		commands.MarkTask(id, "in-progress")

	case "mark-done":
		id := commands.ParseID(os.Args[2])
		commands.MarkTask(id, "done")

	default:
		fmt.Println("Unknown command")
	}
}