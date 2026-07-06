package repo

import (
	"context"
	"errors"
	"fmt"

	"GO_with_C++/internal/entity"

	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type TaskRepo struct {
	db *sql.DB
}

// NewTaskRepo -.
func NewTaskRepo(pg *sql.DB) *TaskRepo {
	return &TaskRepo{pg}
}

func (r *TaskRepo) GetByID(ctx context.Context, taskID string) (entity.Task, error) {

	// Через squirrel сделаю
	// const query = `SELECT id, text, status, created_at, updated_at FROM tasks Where id = $1`

	query, args, err := sq.Select("*").Where(sq.Eq{"id": taskID}).ToSql()

	// sql, args, err := r.db.QueryRowContext().
	// 	Select("id, text, status, created_at, updated_at").
	// 	From("tasks").
	// 	Where(sq.Eq{"id": taskID}).
	// 	ToSql()
	if err != nil {
		return entity.Task{}, fmt.Errorf("TaskRepo - GetByID - r.Builder: %w", err)
	}

	var task entity.Task

	err = r.db.QueryRowContext(ctx, query, args...).
		Scan(&task.ID, &task.Text, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Task{}, entity.ErrTaskNotFound
		}

		return entity.Task{}, fmt.Errorf("TaskRepo - GetByID - r.Pool.QueryRow: %w", err)
	}

	return task, nil
}
