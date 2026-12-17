package auth

import (
	"context"
	"errors"

	"github.com/RevanAdr/zlen/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repo struct {
	sqlc *sqlc.Queries
}

var uniqueViolation string = "2305"

func NewRepo(sqlc *sqlc.Queries) *Repo {
	return &Repo{sqlc: sqlc}
}

func (r *Repo) Create(ctx context.Context, p sqlc.InsertUserParams) (sqlc.User, error) {
	user, err := r.sqlc.InsertUser(ctx, p)

	if err != nil {
		var pgxErr pgconn.PgError
		if errors.Is(err, &pgxErr) && pgxErr.Code == uniqueViolation {
			return sqlc.User{}, ErrPhoneTaken
		}
		return sqlc.User{}, err
	}

	return user, nil
}

func (r *Repo) GetByPhone(ctx context.Context, phone string) (sqlc.User, error) {
	user, err := r.sqlc.GetByPhone(ctx, phone)

	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrInvalidCredentials
	}

	return user, err
}
