package auth

import "errors"

var ErrPhoneTaken error = errors.New("phone number is taken")
