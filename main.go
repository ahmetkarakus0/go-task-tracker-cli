package main

import (
	"fmt"
	"os"

	filemanager "task-tracker-cli/file-manager"
	"task-tracker-cli/helpers"
	taskmanager "task-tracker-cli/task-manager"
)

func main() {
	fileManager := filemanager.NewFileManager[[]taskmanager.Task]("todo.json")
	taskManager := taskmanager.NewTodoList(os.Args, fileManager)

	argValidationErr := taskManager.ValidateArgs()
	if argValidationErr != nil {
		fmt.Println(argValidationErr)
		os.Exit(1)
	}

	switch os.Args[1] {
	case taskmanager.HELP_FLAG:
		taskManager.HelpFlag()
	case taskmanager.ADD_FLAG:
		addedTask, addTaskErr := taskManager.Add()
		if addTaskErr != nil {
			fmt.Println(addTaskErr)
			os.Exit(1)
		}
		fmt.Println(taskmanager.ADD_SUCCESS_MESSAGE, addedTask.Id, addedTask.Description)
	case taskmanager.LIST_FLAG:
		list, err := taskManager.List()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		printTasks(list)
	case taskmanager.LIST_BY_STATUS:
		list, err := taskManager.ListByStatus()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		printTasks(list)
	case taskmanager.UPDATE_FLAG:
		updatedTask, err := taskManager.Update()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(taskmanager.UPDATE_SUCCESS_MESSAGE, updatedTask.Id, updatedTask.Description)
	case taskmanager.UPDATE_STATUS_FLAG:
		updatedTask, err := taskManager.UpdateStatus()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(taskmanager.UPDATE_STATUS_SUCCESS_MESSAGE, updatedTask.Id, updatedTask.Status)
	case taskmanager.DELETE_FLAG:
		deletedTask, err := taskManager.Delete()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(taskmanager.DELETE_SUCCESS_MESSAGE, deletedTask.Id, deletedTask.Description)
	default:
		fmt.Println(taskmanager.UNKNOWN_FLAG_MESSAGE)
		os.Exit(2)
	}

}

func printTasks(tasks []taskmanager.Task) {
	if len(tasks) == 0 {
		fmt.Println("no tasks found")
		return
	}

	for _, val := range tasks {
		fmt.Println("Id:", val.Id, "Description:", val.Description, "Status:", val.Status, "Created At:", helpers.FormatDate(val.CreatedAt), "Updated At:", helpers.FormatDate(val.UpdatedAt))
	}
}
