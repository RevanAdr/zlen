package user

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]UserResponse, error) {
	responses, err := s.repo.List(ctx)
	if err != nil {
		return []UserResponse{}, err
	}
	return ToResponses(responses), nil
}

func (s *Service) Get(ctx context.Context, id int) (UserResponse, error) {
	response, err := s.repo.Get(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}
	return ToResponse(response), nil
}

func (s *Service) Create(ctx context.Context, user UserRequest) (UserCreateResponse, error) {
	response, err := s.repo.Create(ctx, user)
	if err != nil {
		return UserCreateResponse{}, err
	}
	return ToCreateRepsonse(response), nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	_, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	rErr := s.repo.Delete(ctx, id)
	if rErr != nil {
		return rErr
	}
	return nil
}

func (s *Service) FindByEmail(ctx context.Context, email string) (LoginResponse, error) {
	response, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return LoginResponse{}, err
	}
	return response, nil
}
