package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Revolte0/task-manager/internal/model"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	p := &PostgresRepo{
		db: db,
	}
	return p
}

func (p *PostgresRepo) GetByID(id int) (model.Task, error) {
	var task model.Task
	err := p.db.QueryRowContext(context.Background(), "SELECT id, title, completed FROM tasks WHERE id = $1", id).Scan(&task.ID, &task.Title, &task.Completed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Task{}, errors.New("task not found")
		} else {
			return model.Task{}, fmt.Errorf("querry error: %v", err)
		}
	}
	return task, nil
}

func (p *PostgresRepo) Save(task model.Task) error {
	_, err := p.db.ExecContext(context.Background(), "INSERT INTO tasks (id, title, completed) VALUES ($1, $2, $3)", task.ID, task.Title, task.Completed)
	if err != nil {
		return fmt.Errorf("insert error: %v", err)
	}
	return nil
}

func (p *PostgresRepo) Update(task model.Task) error {
	result, err := p.db.ExecContext(context.Background(), "UPDATE tasks SET title = $1, completed = $2 WHERE id = $3", task.Title, task.Completed, task.ID)
	if err != nil {
		return fmt.Errorf("update error: %v", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected error: %v", err)
	}
	if rows == 0 {
		return errors.New("task not found")
	}
	return nil
}
