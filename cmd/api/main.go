package main

import (
	"fmt"
	"os"
	"todo-in-terminal/internal/todo"
)

func main() {
	args := os.Args[1:]
	fmt.Println("Arguments:", args)

	if len(args) == 0 {
		fmt.Println("No command provided. Use: list, add, etc.")
		return
	}

	manager := todo.NewManager("todos.json")
	switch args[0] {
	case "list":
		manager.ReadTasks()
	case "add":
		handleAdd(manager, args[1:])
	case "done", "toggle":
		handleDone(manager, args[1:])
	case "help":
		handleHelp()
	default:
		fmt.Printf("Unknown command: %s. Use 'help' for available commands.\n", args[0])
	}
}

func handleAdd(manager *todo.Manager, args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: add <text> [tag]")
		fmt.Println("Example: add 'Buy groceries' personal")
		return
	}

	text := args[0]
	tag := ""
	if len(args) > 1 {
		tag = args[1]
	}

	task := todo.Task{
		Text: text,
		Tag:  tag,
		Done: false,
		UpTo: "",
	}

	addedTask, err := manager.Add(task)
	if err != nil {
		fmt.Printf("Error adding task: %v\n", err)
		return
	}

	fmt.Printf("Task added successfully! ID: %s\n", addedTask.ID)
}

func handleDone(manager *todo.Manager, args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: done <id>")
		fmt.Println("Example: done 1703123456789012345")
		return
	}

	id := args[0]
	updatedTask, err := manager.ChnageStatus(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	status := "not done"
	if updatedTask.Done {
		status = "done"
	}
	fmt.Printf("Task %s marked as %s\n", id, status)
}

func handleHelp() {
	fmt.Println("\n=== Todo App Commands ===")
	fmt.Println("  list              - List all tasks")
	fmt.Println("  add <text> [tag]  - Add a new task")
	fmt.Println("  done <id>         - Toggle task status (done/not done)")
	fmt.Println("  toggle <id>       - Same as 'done'")
	fmt.Println("  help              - Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  make run ARGS=\"list\"")
	fmt.Println("  make run ARGS=\"add 'Buy groceries' personal\"")
	fmt.Println("  make run ARGS=\"done 1703123456789012345\"")
	fmt.Println()
}
