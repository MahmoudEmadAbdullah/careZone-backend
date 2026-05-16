package user

import (
	"careZone-backend/internal/infrastructure/httpx"
	"net/http"
)

type Handler struct {
	userService *Service
}

func NewHandler(userService *Service) *Handler { return &Handler{userService: userService} }

func (handler *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /v1/users/find-me", httpx.RequireAuth(http.HandlerFunc(handler.findMe)))
}

func (handler *Handler) findMe(w http.ResponseWriter, r *http.Request) {
	currentUser := httpx.CurrentUser(r)
	user, err := handler.userService.FindLoggedUser(r.Context(), currentUser.ID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteOK(w, http.StatusOK, map[string]any{
		"message": "تم استرجاع المستخدم بنجاح",
		"data":    user,
	})
}
