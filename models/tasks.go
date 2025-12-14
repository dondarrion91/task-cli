package models

import (
	"encoding/json"
	"fmt"
	"time"
)

type Status int

const (
	Todo Status = iota
	InProgress
	Done
)

var statusName = map[Status]string{
	Todo:       "todo",
	InProgress: "in-progress",
	Done:       "done",
}

var statusValue = map[string]Status{
	"todo":        Todo,
	"in-progress": InProgress,
	"done":        Done,
}

func (s *Status) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}

	val, ok := statusValue[str]
	if !ok {
		return fmt.Errorf("invalid status: %s", str)
	}

	*s = val
	return nil
}

func (ss Status) String() string {
	return statusName[ss]
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type Task struct {
	Id          int       `json:"id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewTask(id int, description string) *Task {
	newTask := Task{
		Id:          id,
		Description: description,
		Status:      Todo,
	}

	now := time.Now()

	newTask.CreatedAt = now
	newTask.UpdatedAt = now

	return &newTask
}
