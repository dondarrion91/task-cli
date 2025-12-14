package services

import (
	"dondarrion91/task-tracker/models"
	r "dondarrion91/task-tracker/repository"
)

type TaskService struct {
	repo *r.TaskRepository
}

func NewTaskService(r *r.TaskRepository) *TaskService {
	return &TaskService{repo: r}
}

func (s *TaskService) GetTasks(status string) ([]models.Task, error) {
	return s.repo.LoadTasks(status)
}

func (s *TaskService) AddTask(description string) (int, error) {
	return s.repo.AddTask(description)
}

func (s *TaskService) Update(id int, description string) (models.Task, error) {
	return s.repo.UpdateTask(id, description)
}

func (s *TaskService) Delete(id int) (models.Task, error) {
	return s.repo.DeleteTask(id)
}

func (s *TaskService) MarkInProgress(id int) (models.Task, error) {
	return s.repo.MarkInProgress(id)
}

func (s *TaskService) MarkDone(id int) (models.Task, error) {
	return s.repo.MarkDone(id)
}
