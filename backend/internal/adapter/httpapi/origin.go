package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
)

var errOriginNotAllowed = errors.New("origin is not allowed")

// AllowOnlyOwnPages keeps other websites in the browser of the marketer away from next. There is no login, so
// a page elsewhere could otherwise approve campaigns or spend money. The host check stops a website that
// points its own name to this computer: the browser takes its requests for same-origin ones.
func AllowOnlyOwnPages(allowedHosts []string, logger *slog.Logger, next http.Handler) http.Handler {
	crossOrigin := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestURL := url.URL{Host: r.Host}
		if !slices.Contains(allowedHosts, requestURL.Hostname()) || crossOrigin.Check(r) != nil {
			writeError(w, r, logger, errOriginNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}
