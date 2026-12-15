package auth

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type Svc struct {
	repo  *Repo
	token *TokenManager
}

func NewSvc(repo *Repo, token *TokenManager) *Svc {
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

	response := ToResponse(user, token)

	return *response, err
}
