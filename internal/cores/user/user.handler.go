package user

import (
	"careZone-backend/internal/infrastructure/httpx"
	"net/http"
)

// Handler is a thin transport layer — DTO binding, calling Service, mapping
// to JSON. All business decisions stay in Service.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes registers the user endpoints. /v1 prefix is applied here for
// proximity to the routes themselves.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /v1/users/find-me", httpx.RequireAuth(http.HandlerFunc(h.findMe)))
}

func (h *Handler) findMe(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	user, err := h.svc.FindLogged(r.Context(), u.ID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteOK(w, http.StatusOK, map[string]any{
		"message": "تم استرجاع المستخدم بنجاح",
		"data":    user,
	})
}
