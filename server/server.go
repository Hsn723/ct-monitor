package server

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/Hsn723/ct-monitor/cacher"
	"github.com/Hsn723/ct-monitor/config"
	"github.com/justinas/alice"
	"github.com/spf13/afero"
)

const (
	domainAPI         = "/v1/domain/{domain}"
	fingerprintAPI    = "/v1/fingerprint/{fingerprint}"
	idAPI             = "/v1/id/{id}"
	requestContextKey = "request_id"
)

var (
	//go:embed template/domain.html
	domainHTMLTemplate string
	//go:embed template/issuance.html
	issuanceHTMLTemplate string
)

type apiHandler struct {
	logger *slog.Logger
	cacher cacher.ICacher
}

func (h *apiHandler) setRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestContext := r.Context().Value(requestContextKey)
		if requestContext == nil {
			requestHeader := r.Header.Get("X-Request-ID")
			if requestHeader == "" {
				requestHeader = strconv.FormatInt(time.Now().UnixNano(), 10)
			}
			ctx := context.WithValue(r.Context(), requestContextKey, requestHeader) //nolint: staticcheck
			r = r.WithContext(ctx)
		}
		next.ServeHTTP(w, r)
	})
}

func (h *apiHandler) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.logger.InfoContext(r.Context(), "incoming request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func (h *apiHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("OK"))
	if err != nil {
		h.logger.Error("failed to write health response", "error", err)
	}
}

func (h *apiHandler) findIssuanceByFingerprint(fingerprint string, issuances map[string][]api.Issuance) (api.Issuance, bool) {
	for _, domainIssuances := range issuances {
		for _, issuance := range domainIssuances {
			if issuance.CertSHA256 == fingerprint {
				return issuance, true
			}
		}
	}
	return api.Issuance{}, false
}

func (h *apiHandler) findIssuanceByID(id uint64, issuances map[string][]api.Issuance) (api.Issuance, bool) {
	for _, domainIssuances := range issuances {
		for _, issuance := range domainIssuances {
			if issuance.ID == id {
				return issuance, true
			}
		}
	}
	return api.Issuance{}, false
}

func (h *apiHandler) renderResponse(w http.ResponseWriter, r *http.Request, payload any, htmlTemplate string) {
	accept := r.Header.Get("Accept")
	if strings.Contains(accept, "text/html") {
		tmpl, err := template.New("response").Parse(htmlTemplate)
		if err != nil {
			h.logger.Error("failed to parse HTML template", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		var buf bytes.Buffer
		err = tmpl.Execute(&buf, payload)
		if err != nil {
			h.logger.Error("failed to execute HTML template", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(buf.Bytes())
		if err != nil {
			h.logger.Error("failed to write response", "error", err)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(payload)
	if err != nil {
		h.logger.Error("failed to marshal issuance(s)", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(data)
	if err != nil {
		h.logger.Error("failed to write response", "error", err)
	}
}

func (h *apiHandler) handleDomain(w http.ResponseWriter, r *http.Request) {
	domain := r.PathValue("domain")
	issuances, err := h.cacher.RetrieveIssuances(r.Context(), domain)
	if err != nil {
		h.logger.Error("failed to retrieve issuances", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.renderResponse(w, r, issuances, domainHTMLTemplate)
}

func (h *apiHandler) handleFingerprint(w http.ResponseWriter, r *http.Request) {
	fingerprint := r.PathValue("fingerprint")
	issuances, err := h.cacher.RetrieveAllIssuances(r.Context())
	if err != nil {
		h.logger.Error("failed to retrieve issuances", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	issuance, found := h.findIssuanceByFingerprint(fingerprint, issuances)
	if !found {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	h.renderResponse(w, r, issuance, issuanceHTMLTemplate)
}

func (h *apiHandler) handleID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		h.logger.Error("invalid ID format", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	issuances, err := h.cacher.RetrieveAllIssuances(r.Context())
	if err != nil {
		h.logger.Error("failed to retrieve issuances", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	issuance, found := h.findIssuanceByID(id, issuances)
	if !found {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	h.renderResponse(w, r, issuance, issuanceHTMLTemplate)
}

// NewServer creates a new HTTP server.
func NewServer(addr string, fs afero.Fs, config *config.CacheConfig, logger *slog.Logger) *http.Server {
	var cache cacher.ICacher = &cacher.NoOpCacher{}
	if config != nil {
		c, err := cacher.NewKVSCacher(fs, *config)
		if err != nil {
			logger.Error("failed to create cacher", "error", err)
		} else {
			cache = c
		}
	}
	handler := &apiHandler{
		logger: logger,
		cacher: cache,
	}
	mux := http.NewServeMux()
	middleware := alice.New(
		handler.setRequestID,
		handler.logRequest,
	)

	mux.Handle("/healthz", middleware.ThenFunc(handler.handleHealth))
	mux.Handle("GET "+domainAPI, middleware.ThenFunc(handler.handleDomain))
	mux.Handle("GET "+fingerprintAPI, middleware.ThenFunc(handler.handleFingerprint))
	mux.Handle("GET "+idAPI, middleware.ThenFunc(handler.handleID))

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
	}
}
