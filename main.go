package main

import (
	"dondarrion91/task-tracker/options"
	"dondarrion91/task-tracker/repository"
	"dondarrion91/task-tracker/services"
	"dondarrion91/task-tracker/tasks"
	"flag"
	"fmt"
	"os"
)

func main() {
	errorMessage := "expected 'add','update','delete','mark-in-progress','mark-in-done' or 'list' subcommands"

	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
	deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
	inProgressCmd := flag.NewFlagSet("mark-in-progress", flag.ExitOnError)
	doneCmd := flag.NewFlagSet("mark-in-done", flag.ExitOnError)
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)

	if len(os.Args) < 2 {
		fmt.Println(errorMessage)
		os.Exit(1)
	}

	taskRepo := repository.NewTaskRepository("tasksDatabase")
	taskService := services.NewTaskService(taskRepo)
	taskHandler := tasks.NewHandler(taskService)

	switch os.Args[1] {
	case "add":
		options.AddOption(addCmd, taskHandler)
	case "update":
		options.UpdateOption(updateCmd, taskHandler)
	case "delete":
		options.DeleteOption(deleteCmd, taskHandler)
	case "mark-in-progress":
		options.MarkInProgressOption(inProgressCmd, taskHandler)
	case "mark-done":
		options.MarkDoneOption(doneCmd, taskHandler)
	case "list":
		options.ListTasks(listCmd, taskHandler)
	default:
		fmt.Println(errorMessage)
		os.Exit(1)
	}
}
