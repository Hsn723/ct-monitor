package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Hsn723/ct-monitor/cacher"
	"github.com/Hsn723/ct-monitor/config"
	"github.com/justinas/alice"
	"github.com/spf13/afero"
)

const (
	domainAPI      = "/v1/domain/{domain}"
	fingerprintAPI = "/v1/fingerprint/{domain}/{fingerprint}"
)

type apiHandler struct {
	logger *slog.Logger
	cacher cacher.ICacher
}

func (h *apiHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("OK"))
	if err != nil {
		h.logger.Error("failed to write health response", "error", err)
	}
}

func (h *apiHandler) setContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func (h *apiHandler) handleDomain(w http.ResponseWriter, r *http.Request) {
	domain := r.PathValue("domain")
	issuances, err := h.cacher.RetrieveIssuances(r.Context(), domain)
	if err != nil {
		h.logger.Error("failed to retrieve issuances", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	data, err := json.Marshal(issuances)
	if err != nil {
		h.logger.Error("failed to marshal issuances", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(data)
	if err != nil {
		h.logger.Error("failed to write response", "error", err)
	}
}

func (h *apiHandler) handleFingerprint(w http.ResponseWriter, r *http.Request) {
	domain := r.PathValue("domain")
	fingerprint := r.PathValue("fingerprint")
	issuances, err := h.cacher.RetrieveIssuances(r.Context(), domain)
	if err != nil {
		h.logger.Error("failed to retrieve issuances", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	for _, issuance := range issuances {
		if issuance.CertSHA256 == fingerprint {
			data, err := json.Marshal(issuance)
			if err != nil {
				h.logger.Error("failed to marshal issuance", "error", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, err = w.Write(data)
			if err != nil {
				h.logger.Error("failed to write response", "error", err)
			}
			return
		}
	}
	http.Error(w, "Not Found", http.StatusNotFound)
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
		handler.setContentType,
	)

	mux.HandleFunc("/healthz", handler.handleHealth)
	mux.Handle("GET "+domainAPI, middleware.ThenFunc(handler.handleDomain))
	mux.Handle("GET "+fingerprintAPI, middleware.ThenFunc(handler.handleFingerprint))

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
	}
}
