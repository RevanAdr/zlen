package auth

import (
	"context"

	"github.com/RevanAdr/zlen/internal/db/sqlc"
	"golang.org/x/crypto/bcrypt"
)

type userGetter interface {
	Create(ctx context.Context, p sqlc.InsertUserParams) (sqlc.User, error)
	GetByPhone(ctx context.Context, phone string) (sqlc.User, error)
}

type Svc struct {
	repo  userGetter
	token *TokenManager
}

func NewSvc(repo userGetter, token *TokenManager) *Svc {
	return &Svc{repo: repo, token: token}
}

func (s *Svc) Register(ctx context.Context, req Request) (Response, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	if err != nil {
		return Response{}, err
	}

	user, err := s.repo.Create(ctx, *req.toParam(string(hashed)))

	if err != nil {
		return Response{}, err
	}

	token, err := s.token.Issue(user.ID.String())

	if err != nil {
		return Response{}, err
	}

	return *ToResponse(user, token), err
}

func (s *Svc) Login(ctx context.Context, req LoginRequest) (Response, error) {
	user, err := s.repo.GetByPhone(ctx, req.Phone)

	if err != nil {
		return Response{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))

	if err != nil {
		return Response{}, ErrInvalidCredentials
	}

	token, err := s.token.Issue(user.ID.String())

	if err != nil {
		return Response{}, err
	}

	return *ToResponse(user, token), nil
}
