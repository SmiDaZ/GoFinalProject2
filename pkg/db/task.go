package db

import (
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type TaskStorage struct {
	db *sqlx.DB
}

func NewTaskStorage(db *sqlx.DB) *TaskStorage {
	return &TaskStorage{db: db}
}

type Task struct {
	Id      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func (s *TaskStorage) AddTask(task Task) (int64, error) {
	result, err := s.db.Exec(
		`INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		task.Date, task.Title, task.Comment, task.Repeat,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *TaskStorage) GetTasks(limit int) ([]Task, error) {
	var tasks []Task
	err := s.db.Select(&tasks,
		`SELECT id, date, title, comment, repeat 
		FROM scheduler ORDER BY date DESC LIMIT ?`,
		limit,
	)
	return tasks, err
}

func (s *TaskStorage) SearchByDate(date string) ([]Task, error) {
	var tasks []Task
	err := s.db.Select(&tasks,
		`SELECT id, date, title, comment, repeat 
		FROM scheduler WHERE date = ? ORDER BY date DESC`,
		date,
	)
	return tasks, err
}

func (s *TaskStorage) SearchByText(text string) ([]Task, error) {
	var tasks []Task
	err := s.db.Select(&tasks,
		`SELECT id, date, title, comment, repeat 
		FROM scheduler 
		WHERE title LIKE ? OR comment LIKE ? 
		ORDER BY date DESC LIMIT 100`,
		"%"+text+"%", "%"+text+"%",
	)
	return tasks, err
}

func (s *TaskStorage) GetTask(id string) (Task, error) {
	var task Task
	err := s.db.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		id,
	).Scan(&task.Id, &task.Date, &task.Title, &task.Comment, &task.Repeat)

	if err == sql.ErrNoRows {
		return task, errors.New("задача не найдена")
	}
	return task, err
}

func (s *TaskStorage) UpdateTask(task Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := s.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.Id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("задача не найдена")
	}
	return nil
}

func (s *TaskStorage) DeleteTask(id string) error {
	res, err := s.db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("задача не найдена")
	}
	return nil
}
