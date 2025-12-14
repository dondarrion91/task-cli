package repository

import (
	"dondarrion91/task-tracker/models"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type TaskRepository struct {
	filePath string
}

func NewTaskRepository(filePath string) *TaskRepository {
	return &TaskRepository{
		filePath: filePath,
	}
}

func (r *TaskRepository) LoadTasks(status string) ([]models.Task, error) {
	var tasks []models.Task
	entries, err := os.ReadDir(r.filePath)

	if err != nil {
		panic(err)
	}

	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}

		data, err := os.ReadFile(filepath.Join(r.filePath, e.Name()))

		if err != nil {
			continue
		}

		var task models.Task

		if err := json.Unmarshal(data, &task); err != nil {
			continue
		}

		if status == "" || task.Status.String() == status {
			tasks = append(tasks, task)
		}
	}

	return tasks, nil
}

func (r *TaskRepository) WriteFile(id int, task models.Task) {
	path := filepath.Join(r.filePath, fmt.Sprintf("task_%d.json", id))
	file, err := os.Create(path)
	check(err)

	defer file.Close()

	taskJson, marshallError := json.Marshal(&task)
	check(marshallError)

	_, writeErr := file.Write(taskJson)
	check(writeErr)
}

func (r *TaskRepository) DeleteFile(id int) error {
	path := filepath.Join(r.filePath, fmt.Sprintf("task_%d.json", id))
	err := os.Remove(path)
	check(err)

	if err != nil {
		return err
	}

	return nil
}

func (r *TaskRepository) AddTask(description string) (int, error) {
	tasks, err := r.LoadTasks("")

	if err != nil {
		panic(err)
	}

	var lastId int

	if len(tasks) == 0 {
		lastId = 1
	} else {
		lastTask := tasks[len(tasks)-1]
		lastId = lastTask.Id + 1
	}

	newTask := models.NewTask(lastId, description)

	r.WriteFile(lastId, *newTask)

	return newTask.Id, nil
}

func (r *TaskRepository) GetTaskById(id int) (models.Task, error) {
	fileName := fmt.Sprintf("task_%d.json", id)
	data, err := os.ReadFile(filepath.Join(r.filePath, fileName))

	if err != nil {
		return models.Task{}, fmt.Errorf("error: task with id: %d doesnt exists", id)
	}

	var task models.Task

	if merr := json.Unmarshal(data, &task); merr != nil {
		panic(merr)
	}

	return task, nil
}

func (r *TaskRepository) UpdateTask(id int, description string) (models.Task, error) {
	task, err := r.GetTaskById(id)

	if err != nil {
		return task, err
	}

	task.Description = description
	task.UpdatedAt = time.Now()

	r.WriteFile(id, task)

	return task, nil
}

func (r *TaskRepository) DeleteTask(id int) (models.Task, error) {
	task, err := r.GetTaskById(id)

	if err != nil {
		return models.Task{}, err
	}

	deleteError := r.DeleteFile(id)

	if deleteError != nil {
		return models.Task{}, deleteError
	}

	return task, nil
}

func (r *TaskRepository) ChangeStatus(id int, status models.Status) (models.Task, error) {
	task, err := r.GetTaskById(id)

	if err != nil {
		return models.Task{}, err
	}

	task.Status = status
	task.UpdatedAt = time.Now()

	r.WriteFile(id, task)

	return task, nil
}

func (r *TaskRepository) MarkInProgress(id int) (models.Task, error) {
	return r.ChangeStatus(id, models.InProgress)
}

func (r *TaskRepository) MarkDone(id int) (models.Task, error) {
	return r.ChangeStatus(id, models.Done)
}
