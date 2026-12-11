# Task Tracker

Sample solution for the [task-tracker](https://roadmap.sh/projects/task-tracker) challenge from [roadmap.sh](https://roadmap.sh/).

Build a CLI app to track tasks and manage to-do list.

## Features

- Add, Update, and Delete tasks
- Mark a task as in progress or done
- List all tasks
- List all tasks that are done
- List all tasks that are not done
- List all tasks that are in progress

## Task Properties

Each task should have the following properties:

- `id`: A unique identifier for the task
- `description`: A short description of the task
- `status`: The status of the task (`todo`, `in_progress`, `done`)
- `created_at`: The date and time when the task was created
- `updated_at`: The date and time when the task was last updated

Tasks are stored in a `todo.json` file in the directory the command is run from. The file is created on the first `--add`.

## Usage

Run `go run . --help` to see all available commands.

### Adding a new task

```
go run . --add "Buy groceries"
# Output: Task added successfuly: 1 Buy groceries
```

### Updating and deleting tasks

```
go run . --update 1 "Buy groceries and cook dinner"
go run . --delete 1
```

### Marking a task as in progress or done

```
go run . --update-status 1 in_progress
go run . --update-status 1 done
```

### Listing all tasks

```
go run . --list
```

### Listing tasks by status

```
go run . --list-by-status done
go run . --list-by-status todo
go run . --list-by-status in_progress
```
