package todo

import (
	"database/sql"
	"time"
)

// Repository defines the interface for todo data access
type Repository interface {
	Create(todo *Todo) error
	GetAll() ([]Todo, error)
	GetFiltered(completed *bool, limit, offset int) ([]Todo, error)
	GetByID(id uint) (*Todo, error)
	Update(todo *Todo) error
	Delete(id uint) error
}

// repository implements Repository
type repository struct {
	db *sql.DB
}

// NewRepository creates a new repository instance
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(todo *Todo) error {
	query := `INSERT INTO todos (title, description, completed, created_at, updated_at) VALUES (?, ?, ?, ?, ?) RETURNING id`
	now := time.Now()
	err := r.db.QueryRow(query, todo.Title, todo.Description, todo.Completed, now, now).Scan(&todo.ID)
	if err != nil {
		return err
	}
	todo.CreatedAt = now
	todo.UpdatedAt = now
	return nil
}

func (r *repository) GetAll() ([]Todo, error) {
	return r.GetFiltered(nil, -1, 0)
}

func (r *repository) GetFiltered(completed *bool, limit, offset int) ([]Todo, error) {
	query := `SELECT id, title, description, completed, created_at, updated_at FROM todos`
	var args []interface{}

	if completed != nil {
		query += ` WHERE completed = ?`
		args = append(args, *completed)
	}

	query += ` ORDER BY created_at DESC`

	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	if offset > 0 {
		query += ` OFFSET ?`
		args = append(args, offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var todo Todo
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	return todos, rows.Err()
}

func (r *repository) GetByID(id uint) (*Todo, error) {
	query := `SELECT id, title, description, completed, created_at, updated_at FROM todos WHERE id = ?`
	var todo Todo
	err := r.db.QueryRow(query, id).Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *repository) Update(todo *Todo) error {
	query := `UPDATE todos SET title = ?, description = ?, completed = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.Exec(query, todo.Title, todo.Description, todo.Completed, time.Now(), todo.ID)
	if err != nil {
		return err
	}
	todo.UpdatedAt = time.Now()
	return nil
}

func (r *repository) Delete(id uint) error {
	query := `DELETE FROM todos WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}