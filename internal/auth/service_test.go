package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/RevanAdr/zlen/internal/auth"
	"github.com/RevanAdr/zlen/internal/db/sqlc"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type fakeRepo struct {
	user sqlc.User
	err  error
}

func (f fakeRepo) Create(ctx context.Context, p sqlc.InsertUserParams) (sqlc.User, error) {
	return f.user, f.err
}

func (f fakeRepo) GetByPhone(ctx context.Context, phone string) (sqlc.User, error) {
	return f.user, f.err
}

func newSvcWith(t *testing.T, repo fakeRepo) *auth.Svc {
	t.Helper()
	token := auth.NewTokenManager([]byte("sha-key-256"))
	return auth.NewSvc(repo, token)
}

func newSvcActive(t *testing.T, active bool) *auth.Svc {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("strongpassword"), bcrypt.MinCost)

	if err != nil {
		t.Fatal(err)
	}

	repo := fakeRepo{user: sqlc.User{ID: uuid.New(), Name: "test", PhoneNumber: "+6289688263725", PasswordHash: string(hash)}}
	token := auth.NewTokenManager([]byte("sha-key-256"))

	return auth.NewSvc(repo, token)
}

func TestRegisterSvc_PhoneTaken(t *testing.T) {
	svc := newSvcWith(t, fakeRepo{err: auth.ErrPhoneTaken})

	_, err := svc.Register(context.Background(), auth.Request{Name: "test", Phone: "+6289688263725", Password: "strongpassword"})

	if !errors.Is(err, auth.ErrPhoneTaken) {
		t.Errorf("expected ErrPhoneTaken got %v", err)
	}
}

func TestRegisterSvc_DatabaseError(t *testing.T) {
	svc := newSvcWith(t, fakeRepo{err: errors.New("database down")})

	_, err := svc.Register(context.Background(), auth.Request{Name: "test", Phone: "+6289688263725", Password: "strongpassword"})

	if err == nil {
		t.Errorf("expected error got nil")
	}
}

func TestRegisterSvc_IssueFail(t *testing.T) {
	svc := newSvcWith(t, fakeRepo{err: nil})

	resp, err := svc.Register(context.Background(), auth.Request{Name: "test", Phone: "+6289688263725", Password: "strongpassword"})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	if resp.Token == "" {
		t.Errorf("expected token, got nil")
	}

}

func TestLoginSvc_WrongPassword(t *testing.T) {
	svc := newSvcActive(t, true)

	_, err := svc.Login(context.Background(), auth.LoginRequest{Phone: "+6289688263725", Password: "wrongpassword"})

	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}

}

func TestLoginSvc_PhoneNotFound(t *testing.T) {
	svc := newSvcWith(t, fakeRepo{err: auth.ErrInvalidCredentials})

	_, err := svc.Login(context.Background(), auth.LoginRequest{Phone: "+6289688263725", Password: "wrongpassword"})

	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginSvc_Success(t *testing.T) {
	svc := newSvcActive(t, true)

	resp, err := svc.Login(context.Background(), auth.LoginRequest{Phone: "+6289688263725", Password: "strongpassword"})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	if resp.Token == "" {
		t.Errorf("expected token, got nil")
	}
}
