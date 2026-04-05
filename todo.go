package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type TODO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func createNewTask() {

	var name string
	fmt.Print("Enter name: ")
	fmt.Scanln(&name)

	var description string
	fmt.Print("Enter description: ")
	fmt.Scanln(&description)

	todo := TODO{
		Name:        name,
		Description: description,
	}

	// Read existing todos
	data, _ := os.ReadFile("todos.json")
	var todos []TODO
	json.Unmarshal(data, &todos)

	// Append new one
	todos = append(todos, todo)

	// Write back to file
	updated, err := json.Marshal(todos)
	if err != nil {
		fmt.Println("Error saving task:", err)
		return
	}
	os.WriteFile("todos.json", updated, 0644)
	fmt.Println("Task saved!")
}

func viewAllTasks() {
	data, err := os.ReadFile("todos.json")

	if err != nil {
		fmt.Println(err, "Ein Fehler ist passiert. Es ist unmöglich die Todos zu lesen")
		return
	}

	var todos []TODO
	json.Unmarshal(data, &todos)
	if len(todos) == 0 {
		fmt.Println("Keine Todos gefunden")
		return
	}

	for _, todo := range todos {
		fmt.Println(todo.Name + " - " + todo.Description)
	}
}

func deleteLastTask() {
	// Read existing todos
	data, _ := os.ReadFile("todos.json")
	var todos []TODO
	json.Unmarshal(data, &todos)

	if len(todos) == 0 {
		fmt.Println("Inpossible to delete the last task. Es gibt kein Task überhaupt")
		return
	}

	todos = todos[:len(todos)-1]

	// Write back to file
	updated, err := json.Marshal(todos)
	if err != nil {
		fmt.Println("Error deleting task:", err)
		return
	}
	os.WriteFile("todos.json", updated, 0644)
	fmt.Println("Task deleted successfully")
}
