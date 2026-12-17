package auth

import (
	"strings"

	"github.com/RevanAdr/zlen/internal/db/sqlc"
)

type Request struct {
	Name     string `json:"name" validate:"required,min=3"`
	Phone    string `json:"phone" validate:"required,e164"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Phone    string `json:"phone" validate:"required,e164"`
	Password string `json:"password" validate:"required"`
}

func (r *Request) toParam(pw string) *sqlc.InsertUserParams {
	return &sqlc.InsertUserParams{
		Name:         strings.TrimSpace(r.Name),
		PhoneNumber:  strings.TrimSpace(r.Phone),
		PasswordHash: pw,
	}
}

func ToResponse(u sqlc.User, tok string) *Response {
	return &Response{
		Name:  u.Name,
		Phone: u.PhoneNumber,
		Token: tok,
	}
}

type Response struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Token string `json:"token"`
}
