package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {

	_, err := os.Open("todos.json")
	if errors.Is(err, os.ErrNotExist) {
		os.Create("todos.json")
	}

	fmt.Println("*************************")
	fmt.Println("This is ur CLI TODO App")
	fmt.Println("You can manage here ur TODO, akay delete, create, view")
	fmt.Println("*************************")

	var option int

	for {
		printOptions()

		fmt.Scan(&option)

		switch option {

		case 1:
			createNewTask()
		case 2:
			viewAllTasks()
		case 3:
			deleteLastTask()
		case 4:
			fmt.Println("Bye bye!")
			return

		default:
			fmt.Println("Wrong Option. Versuch`s nochmal, bitte")
		}

	}
}

func printOptions() {
	fmt.Println("1. Create new task")
	fmt.Println("2. View all tasks")
	fmt.Println("3. Delete last task")
	fmt.Println("4. Exit(or ctrc + C)")
}
