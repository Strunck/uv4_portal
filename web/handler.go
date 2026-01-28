package web

import (
	"net/http"

	"github.com/Strunck/uv4_portal/state"
	"github.com/Strunck/uv4_portal/view"
)

// Path /
func PathRoot(s *state.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		view.Show(s).Render(r.Context(), w)
	}
}
