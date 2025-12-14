# Go TASK-CLI Application 

Command-line application written in **Go** for basic CRUD task operations based
in roadmap.sh project.

[https://roadmap.sh/projects/task-tracker](https://roadmap.sh/projects/task-tracker)

## Requirements

- Go **1.25+**

## Installation

Clone the repository and build the binary:

```bash
go build -o task-cli
```

## Usage

Command list:

```bash
# Adding a new task
./task-cli add "Buy groceries"
# Output: Task added successfully (ID: 1)

# Updating and deleting tasks
./task-cli update 1 "Buy groceries and cook dinner"
./task-cli delete 1

# Marking a task as in progress or done
./task-cli mark-in-progress 1
./task-cli mark-done 1

# Listing all tasks
./task-cli list

# Listing tasks by status
./task-cli list done
./task-cli list todo
./task-cli list in-progress

```