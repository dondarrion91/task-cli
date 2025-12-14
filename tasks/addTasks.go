package tasks

import (
	"dondarrion91/task-tracker/models"
	"dondarrion91/task-tracker/services"
	"fmt"
)

type Handler struct {
	service *services.TaskService
}

func NewHandler(s *services.TaskService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) AddTask(description string) string {
	id, err := h.service.AddTask(description)

	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("Task added successfully (ID: %d)", id)
}

func (h *Handler) GetTasks(status string) []models.Task {
	tasks, err := h.service.GetTasks(status)

	if err != nil {
		panic(err)
	}

	return tasks
}

func (h *Handler) Update(id int, description string) (models.Task, error) {
	newTask, err := h.service.Update(id, description)

	if err != nil {
		return newTask, err
	}

	return newTask, nil
}

func (h *Handler) Delete(id int) (string, error) {
	deletedTask, err := h.service.Delete(id)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Task with id %d deleted", deletedTask.Id), nil
}

func (h *Handler) MarkInProgress(id int) (models.Task, error) {
	taskInProgress, err := h.service.MarkInProgress(id)

	if err != nil {
		return models.Task{}, err
	}

	return taskInProgress, nil
}

func (h *Handler) MarkDone(id int) (models.Task, error) {
	taskDone, err := h.service.MarkDone(id)

	if err != nil {
		return models.Task{}, err
	}

	return taskDone, nil
}
