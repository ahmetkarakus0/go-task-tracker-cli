package taskmanager

import (
	"errors"
	"fmt"
	"strconv"
	filemanager "task-tracker-cli/file-manager"
	"time"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

type Task struct {
	Id          int        `json:"id"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type TodoList struct {
	tasks       []Task
	fileManager *filemanager.FileManager[[]Task]
	args        []string
}

const (
	// Messages
	NO_FLAG_MESSAGE      = "execute `go run . --help` to see available commands"
	UNKNOWN_FLAG_MESSAGE = "unknown command. execute `go run . --help` to see available commands"
	ADD_SUCCESS_MESSAGE  = "Task added successfuly:"

	UPDATE_SUCCESS_MESSAGE        = "Task updated successfully:"
	UPDATE_STATUS_SUCCESS_MESSAGE = "Task status updated successfully:"
	DELETE_SUCCESS_MESSAGE        = "Task deleted successfully:"

	INVALID_ID_MESSAGE     = "invalid id. id must be a number"
	TASK_NOT_FOUND_MESSAGE = "task not found"
	INVALID_STATUS_MESSAGE = "invalid status. use one of: todo, in_progress, done"

	UPDATE_USAGE_MESSAGE         = "usage: go run . --update {id} {description}"
	UPDATE_STATUS_USAGE_MESSAGE  = "usage: go run . --update-status {id} {todo|in_progress|done}"
	DELETE_USAGE_MESSAGE         = "usage: go run . --delete {id}"
	LIST_BY_STATUS_USAGE_MESSAGE = "usage: go run . --list-by-status {todo|in_progress|done}"

	// Flags
	HELP_FLAG          = "--help"
	LIST_FLAG          = "--list"
	LIST_BY_STATUS     = "--list-by-status"
	ADD_FLAG           = "--add"
	UPDATE_FLAG        = "--update"
	UPDATE_STATUS_FLAG = "--update-status"
	DELETE_FLAG        = "--delete"

	// File
	TASK_FILE_NAME     = "todo.json"
	OS_FILE_PERMISSION = 0644
)

func NewTodoList(
	args []string,
	fileManager *filemanager.FileManager[[]Task]) *TodoList {
	return &TodoList{
		tasks:       []Task{},
		fileManager: fileManager,
		args:        args,
	}
}

func (t *TodoList) ValidateArgs() error {
	if len(t.args) < 2 {
		return errors.New(NO_FLAG_MESSAGE)
	}
	return nil
}

func (t *TodoList) HelpFlag() {
	fmt.Println("ListAll: go run .", LIST_FLAG)
	fmt.Println("ListAllByStatus: go run .", LIST_BY_STATUS, "{todo|in_progress|done}")
	fmt.Println("Add: go run .", ADD_FLAG, "{description}")
	fmt.Println("Update: go run .", UPDATE_FLAG, "{id} {description}")
	fmt.Println("UpdateStatus: go run .", UPDATE_STATUS_FLAG, "{id} {todo|in_progress|done}")
	fmt.Println("Delete: go run .", DELETE_FLAG, "{id}")

}

func (t *TodoList) Add() (Task, error) {
	var zero Task

	if len(t.args) != 3 {
		return zero, errors.New(UNKNOWN_FLAG_MESSAGE)
	}

	fileData, err := t.fileManager.Read()
	if err != nil {
		return zero, err
	}

	taskId := 1

	if len(fileData) >= 1 {
		taskId = fileData[len(fileData)-1].Id + 1
	}

	newTask := Task{
		Id:          taskId,
		Description: t.args[2],
		Status:      StatusTodo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	t.tasks = fileData
	t.tasks = append(t.tasks, newTask)

	if err := t.fileManager.Write(t.tasks); err != nil {
		return zero, err
	}

	return newTask, nil
}

func (t *TodoList) List() ([]Task, error) {
	var zero []Task

	if len(t.args) != 2 {
		return zero, errors.New(UNKNOWN_FLAG_MESSAGE)
	}

	fileData, err := t.fileManager.Read()
	if err != nil {
		return zero, err
	}

	return fileData, nil
}

func (t *TodoList) ListByStatus() ([]Task, error) {
	if len(t.args) != 3 {
		return nil, errors.New(LIST_BY_STATUS_USAGE_MESSAGE)
	}

	status := TaskStatus(t.args[2])
	if !isValidStatus(status) {
		return nil, errors.New(INVALID_STATUS_MESSAGE)
	}

	fileData, err := t.fileManager.Read()
	if err != nil {
		return nil, err
	}

	var filtered []Task
	for _, task := range fileData {
		if task.Status == status {
			filtered = append(filtered, task)
		}
	}

	return filtered, nil
}

func (t *TodoList) Update() (Task, error) {
	var zero Task

	if len(t.args) != 4 {
		return zero, errors.New(UPDATE_USAGE_MESSAGE)
	}

	tasks, index, err := t.loadTaskByID(t.args[2])
	if err != nil {
		return zero, err
	}

	tasks[index].Description = t.args[3]
	tasks[index].UpdatedAt = time.Now()

	t.tasks = tasks
	if err := t.fileManager.Write(t.tasks); err != nil {
		return zero, err
	}

	return tasks[index], nil
}

func (t *TodoList) UpdateStatus() (Task, error) {
	var zero Task

	if len(t.args) != 4 {
		return zero, errors.New(UPDATE_STATUS_USAGE_MESSAGE)
	}

	status := TaskStatus(t.args[3])
	if !isValidStatus(status) {
		return zero, errors.New(INVALID_STATUS_MESSAGE)
	}

	tasks, index, err := t.loadTaskByID(t.args[2])
	if err != nil {
		return zero, err
	}

	tasks[index].Status = status
	tasks[index].UpdatedAt = time.Now()

	t.tasks = tasks
	if err := t.fileManager.Write(t.tasks); err != nil {
		return zero, err
	}

	return tasks[index], nil
}

func (t *TodoList) Delete() (Task, error) {
	var zero Task

	if len(t.args) != 3 {
		return zero, errors.New(DELETE_USAGE_MESSAGE)
	}

	tasks, index, err := t.loadTaskByID(t.args[2])
	if err != nil {
		return zero, err
	}

	deleted := tasks[index]
	t.tasks = append(tasks[:index], tasks[index+1:]...)

	if err := t.fileManager.Write(t.tasks); err != nil {
		return zero, err
	}

	return deleted, nil
}

func (t *TodoList) loadTaskByID(idArg string) ([]Task, int, error) {
	id, err := strconv.Atoi(idArg)
	if err != nil {
		return nil, -1, errors.New(INVALID_ID_MESSAGE)
	}

	tasks, err := t.fileManager.Read()
	if err != nil {
		return nil, -1, err
	}

	for i, task := range tasks {
		if task.Id == id {
			return tasks, i, nil
		}
	}

	return nil, -1, errors.New(TASK_NOT_FOUND_MESSAGE)
}

func isValidStatus(status TaskStatus) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	}
	return false
}
