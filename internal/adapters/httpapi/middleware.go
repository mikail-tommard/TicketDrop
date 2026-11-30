package httpapi

import (
	"context"
	"net/http"
	"strings"
)

type buyerIDContextKey struct{}

func (a *Api) requireBuyer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			if buyerID := a.buyersByToken[parts[1]]; buyerID != "" {
				ctx := context.WithValue(r.Context(), buyerIDContextKey{}, buyerID)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}

		w.Header().Set("WWW-Authenticate", "Bearer")
		writeJSON(w, http.StatusUnauthorized, "invalid authorization")
	})
}

func buyerIDFromContext(ctx context.Context) (string, bool) {
	buyerID, ok := ctx.Value(buyerIDContextKey{}).(string)
	return buyerID, ok
}
