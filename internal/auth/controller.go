package auth

import (
	"errors"
	"net/http"

	"github.com/RevanAdr/zlen/internal/httpx"
)

type Controller struct {
	svc *Svc
}

func NewController(svc *Svc) *Controller {
	return &Controller{svc: svc}
}

func (c *Controller) Register(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := httpx.DecodeAndValidate(r, &req); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, nil)
		return
	}

	response, err := c.svc.Register(r.Context(), req)

	if err != nil {
		if errors.Is(err, ErrPhoneTaken) {
			httpx.WriteJSON(w, http.StatusConflict, nil)
			return
		}
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, response)
}
