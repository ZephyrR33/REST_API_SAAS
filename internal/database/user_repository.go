package database

import (
	"context"
	"database/sql"
)

type UserRepository struct {
	DB *sql.DB
}

type User struct {
	ID       int
	Email    string
	PassHash string
	Role     string
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) Create(ctx context.Context, email, passHash string) error {
	_, err := r.DB.ExecContext(
		ctx,
		`INSERT INTO users (email, pass_hash) VALUES ($1, $2)`,
		email,
		passHash,
	)
	return err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	row := r.DB.QueryRowContext(
		ctx,
		`SELECT user_id, email, pass_hash, role FROM users WHERE email=$1`,
		email,
	)

	var user User
	err := row.Scan(&user.ID, &user.Email, &user.PassHash, &user.Role)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
