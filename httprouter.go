package httprouter

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
	"go.uber.org/zap"
)

func init() { caddy.RegisterModule(HTTPRouter{}) }

type HTTPRouter struct {
	LookupURL string `json:"lookup_url,omitempty"`
	logger    *zap.Logger
}

func (HTTPRouter) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{ID: "http.handlers.http_router", New: func() caddy.Module { return new(HTTPRouter) }}
}

func (m *HTTPRouter) Provision(ctx caddy.Context) error {
	m.logger = ctx.Logger(m)
	return nil
}

func (m HTTPRouter) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	resp, err := http.Get(fmt.Sprintf("%s/%s", m.LookupURL, r.Host))
	if err != nil {
		http.Error(w, "Lookup error", http.StatusBadGateway)
		m.logger.Error("lookup failed", zap.Error(err), zap.String("host", r.Host))
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		m.logger.Error("failed to read response body", zap.Error(err))
		http.Error(w, "Internal error", http.StatusBadGateway)
		return nil
	}
	if resp.StatusCode == 404 {
		msg := strings.TrimSpace(string(body))
		if msg == "" { msg = "Not found" }
		http.Error(w, msg, http.StatusNotFound)
		return nil
	}

	caddyhttp.SetVar(r.Context(), "backend_upstream", strings.TrimSpace(string(body)))
	return next.ServeHTTP(w, r)
}

var _ caddyhttp.MiddlewareHandler = (*HTTPRouter)(nil)
