package options

import (
	"dondarrion91/task-tracker/models"
	"dondarrion91/task-tracker/tasks"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func getAndValidateId(cmd *flag.FlagSet) int {
	cmd.Parse(os.Args[2:])

	if len(cmd.Args()) == 0 {
		fmt.Println("Error: Missing id as parameter")
		os.Exit(1)
	}

	id, idErr := strconv.Atoi(cmd.Args()[0])

	if idErr != nil {
		fmt.Println("Error: Invalid task id")
		os.Exit(1)
	}

	return id
}

func showJsonResult(err error, task models.Task) {
	if err != nil {
		errorMessage := fmt.Errorf("%s", err.Error())
		fmt.Println(errorMessage)
		os.Exit(1)
	}

	message, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		log.Fatalf("Error marshalling to JSON: %v", err)
	}
	fmt.Println(string(message))
}

func AddOption(cmd *flag.FlagSet, handler *tasks.Handler) {
	cmd.Parse(os.Args[2:])

	if len(cmd.Args()) == 0 {
		fmt.Println("Error: Missing task name as parameter")
		os.Exit(1)
	}

	description := cmd.Args()[0]

	message := handler.AddTask(description)

	fmt.Println(message)
}

func UpdateOption(cmd *flag.FlagSet, handler *tasks.Handler) {
	cmd.Parse(os.Args[2:])

	if len(cmd.Args()) != 2 {
		fmt.Println("Error: Missing task id or description")
		os.Exit(1)
	}

	taskId, idErr := strconv.Atoi(cmd.Args()[0])
	description := cmd.Args()[1]

	if idErr != nil {
		fmt.Println("Error: Invalid task id")
		os.Exit(1)
	}

	updatedTask, err := handler.Update(taskId, description)

	showJsonResult(err, updatedTask)
}

func DeleteOption(cmd *flag.FlagSet, handler *tasks.Handler) {
	id := getAndValidateId(cmd)

	message, err := handler.Delete(id)

	if err != nil {
		errorMessage := fmt.Errorf("%s", err.Error())
		fmt.Println(errorMessage)
	}

	fmt.Println(message)
}

func MarkInProgressOption(cmd *flag.FlagSet, handler *tasks.Handler) {
	id := getAndValidateId(cmd)

	task, err := handler.MarkInProgress(id)

	showJsonResult(err, task)
}

func MarkDoneOption(cmd *flag.FlagSet, handler *tasks.Handler) {
	id := getAndValidateId(cmd)

	task, err := handler.MarkDone(id)

	showJsonResult(err, task)
}

func ListTasks(cmd *flag.FlagSet, handler *tasks.Handler) {
	cmd.Parse(os.Args[2:])

	var status string

	if len(cmd.Args()) > 0 {
		status = cmd.Args()[0]

		statusList := []string{"done", "todo", "in-progress"}

		if !slices.Contains(statusList, status) {
			fmt.Println("Error: Invalid status")
			os.Exit(1)
		}
	} else {
		status = ""
	}

	tasks := handler.GetTasks(status)

	prettyJSON, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Fatalf("Error marshalling to JSON: %v", err)
	}
	fmt.Println(string(prettyJSON))
}
