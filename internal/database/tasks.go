package database

import (
	"database/sql"
	"fmt"
	"restapi-tasks/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)

type TasksStore struct {
	db *sqlx.DB
}

func NewTasksStore(db *sqlx.DB) *TasksStore {
	return &TasksStore{db: db}
}

func (s *TasksStore) GetAll() ([]models.Task, error) {
	var tasks []models.Task

	Query := `
	SELECT id, title, description, completed, created_at updated_at
	 FROM tasks 
	 ORDER BY created_at desc;`

	err := s.db.Select(&tasks, Query)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *TasksStore) GetByID(id int) (*models.Task, error) {
	var task models.Task

	Query := `
	SELECT id, title, description, completed, created_at updated_at
	 FROM tasks 
	 WHERE id = $1;`

	err := s.db.Get(&task, Query, id)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tasks with id %d not fond", id)
	}

	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *TasksStore) Create(input models.CreatedTasksInput) (*models.Task, error) {
	var task models.Task

	query := `
	INSERT INTO tasks (title, description, completed, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5)
	returning id, title, description, completed, created_at, updated_at`

	now := time.Now()

	err := s.db.QueryRowx(query, input.Title, input.Description, input.Completed, now, now).StructScan(&task)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *TasksStore) Update(id int, input models.UpdateTasksInput) (*models.Task, error) {
	task, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if input.Title != nil {
		task.Title = *input.Title
	}
	if input.Description != nil {
		task.Description = *input.Description
	}
	if input.Completed != nil {
		task.Completed = *input.Completed
	}
	task.UpdatedAt = time.Now()

	query := `
	UPDATE tasks 
	SET title = $1, description = $2, completed = $3, updated_at = $4
	WHERE id = $5
	returning id, title, description, completed, created_at, updated_at;
	`
	var updateTask models.Task

	err = s.db.QueryRowx(query, task.Title, task.Description, task.Completed, task.UpdatedAt, id).StructScan(&updateTask)
	if err != nil {
		return nil, err
	}
	return &updateTask, nil
}

func (s *TasksStore) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = $1
	`
	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("task with id %d not found", id)
	}
	return nil
}
