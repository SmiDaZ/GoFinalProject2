package utils

import (
	"errors"
	"time"

	"github.com/SmiDaZ/GoFinalProject/pkg/db"
)

type TaskService struct {
	storage *db.TaskStorage
}

func NewTaskService(storage *db.TaskStorage) *TaskService {
	return &TaskService{storage: storage}
}

func (s *TaskService) AddTask(task db.Task) (int64, error) {
	if task.Title == "" {
		return 0, errors.New("не указан заголовок задачи")
	}

	if task.Date == "" {
		task.Date = time.Now().Format(TimeFormat)
	} else {
		if _, err := time.Parse(TimeFormat, task.Date); err != nil {
			return 0, errors.New("неправильный формат даты")
		}
	}

	now := time.Now()
	currentDate := now.Format(TimeFormat)

	if task.Date < currentDate {
		if task.Repeat == "" {
			task.Date = currentDate
		} else {
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return 0, err
			}
			task.Date = nextDate
		}
	}

	return s.storage.AddTask(task)
}

func (s *TaskService) GetTasks(limit int) ([]db.Task, error) {
	return s.storage.GetTasks(limit)
}

func (s *TaskService) SearchTasks(search string) ([]db.Task, error) {
	date, err := time.Parse("02.01.2006", search)
	if err == nil {
		return s.storage.SearchByDate(date.Format(TimeFormat))
	}
	return s.storage.SearchByText(search)
}

func (s *TaskService) GetTask(id string) (db.Task, error) {
	return s.storage.GetTask(id)
}

func (s *TaskService) UpdateTask(task db.Task) error {
	if task.Title == "" {
		return errors.New("заголовок не может быть пустым")
	}
	return s.storage.UpdateTask(task)
}

func (s *TaskService) DeleteTask(id string) error {
	return s.storage.DeleteTask(id)
}
