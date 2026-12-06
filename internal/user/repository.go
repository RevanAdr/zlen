package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	Db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{Db: db}
}

func (r *Repository) List(ctx context.Context) ([]User, error) {
	results, err := r.Db.Query(ctx, "SELECT id, name, role FROM users;")
	if err != nil {
		return nil, err
	}
	defer results.Close()

	var users []User

	for results.Next() {
		user := User{}
		if err := results.Scan(&user.Id, &user.Name, &user.Role); err != nil {
			return users, err
		}
		users = append(users, user)
	}

	return users, nil

}

func (r *Repository) Get(ctx context.Context, id int) (User, error) {
	var result User
	err := r.Db.QueryRow(ctx, "SELECT id, name, role FROM users WHERE id = $1", id).Scan(&result.Id, &result.Name, &result.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return result, err
}

func (r *Repository) Create(ctx context.Context, user UserRequest) (UserCreate, error) {
	result := UserCreate{}
	err := r.Db.QueryRow(ctx, "INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id, name, role, email", user.Name, user.Email, user.Password).Scan(&result.Id, &result.Name, &result.Role, &result.Email)
	if err != nil {
		return result, err
	}
	return result, nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	tx, err := r.Db.Begin(ctx)
	if err != nil {
		return err
	}

	_, rErr := tx.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if rErr != nil {
		tx.Rollback(ctx)
		return rErr
	}

	if comerr := tx.Commit(ctx); comerr != nil {
		tx.Rollback(ctx)
		return comerr
	}
	return nil
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (LoginResponse, error) {
	result := LoginResponse{}
	err := r.Db.QueryRow(ctx, "SELECT id, name, email, password FROM users WHERE email = $1", email).Scan(&result.ID, &result.Name, &result.Email, &result.Password)

	if errors.Is(err, pgx.ErrNoRows) {
		return result, ErrNotFound
	}
	return result, err
}
