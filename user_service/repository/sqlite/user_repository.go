package sqlite

import (
	"99-be-exec/user_service/interfaces"
	"database/sql"
	"time"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) interfaces.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetAll(pageNum, pageSize int) ([]interfaces.User, error) {
	offset := (pageNum - 1) * pageSize

	rows, err := r.db.Query(
		"SELECT id, name, created_at, updated_at FROM users ORDER BY created_at DESC LIMIT ? OFFSET ?",
		pageSize, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []interfaces.User{}
	for rows.Next() {
		var user interfaces.User
		err := rows.Scan(&user.ID, &user.Name, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *userRepository) GetByID(id int64) (*interfaces.User, error) {
	var user interfaces.User
	err := r.db.QueryRow(
		"SELECT id, name, created_at, updated_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Name, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil // User not found
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Create(name string) (*interfaces.User, error) {
	timeNow := time.Now().UnixMicro()

	result, err := r.db.Exec(
		"INSERT INTO users (name, created_at, updated_at) VALUES (?, ?, ?)",
		name, timeNow, timeNow,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &interfaces.User{
		ID:        id,
		Name:      name,
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
	}, nil
}
