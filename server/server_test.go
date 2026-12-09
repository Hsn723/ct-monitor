//go:build test
// +build test

package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/Hsn723/ct-monitor/config"
	mock_cacher "github.com/Hsn723/ct-monitor/mock/cacher"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHandleSetRequestID(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/dummy", nil)
	w := httptest.NewRecorder()

	handler := &apiHandler{}
	middleware := handler.setRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Context().Value(requestContextKey)
		assert.NotNil(t, requestID)
		w.WriteHeader(http.StatusOK)
	}))
	middleware.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHandleLogRequest(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/dummy", nil)
	w := httptest.NewRecorder()

	buf := new(bytes.Buffer)
	logger := slog.New(slog.NewJSONHandler(buf, nil))

	handler := &apiHandler{
		logger: logger,
	}
	middleware := handler.logRequest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	middleware.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "incoming request")
}

func TestHandleHealth(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler := &apiHandler{}
	handler.handleHealth(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 OK, got %d", resp.StatusCode)
	}
}

func TestHandleDomain(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title            string
		cacheResponse    []api.Issuance
		cacheError       bool
		expectedStatus   int
		expectedContents []string
	}{
		{
			title:            "IssuancesRetrieved",
			cacheResponse:    []api.Issuance{{Domains: []string{"example.com"}, CertSHA256: "abc123"}},
			expectedStatus:   http.StatusOK,
			expectedContents: []string{"example.com", "abc123"},
		},
		{
			title:          "NoIssuances",
			cacheResponse:  nil,
			expectedStatus: http.StatusOK,
		},
		{
			title:          "CacheError",
			cacheError:     true,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			mockCacher := mock_cacher.NewMockICacher(ctrl)
			if tc.cacheError {
				mockCacher.EXPECT().RetrieveIssuances(gomock.Any(), "example.com").Return(nil, assert.AnError)
			} else {
				mockCacher.EXPECT().RetrieveIssuances(gomock.Any(), "example.com").Return(tc.cacheResponse, nil)
			}

			req := httptest.NewRequest(http.MethodGet, "/v1/domain/example.com", nil)
			w := httptest.NewRecorder()

			buf := new(bytes.Buffer)
			logger := slog.New(slog.NewJSONHandler(buf, nil))

			handler := &apiHandler{
				cacher: mockCacher,
				logger: logger,
			}

			mux := http.NewServeMux()
			mux.HandleFunc("GET "+domainAPI, handler.handleDomain)
			mux.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
			body := w.Body.String()
			for _, content := range tc.expectedContents {
				assert.Contains(t, body, content)
			}
		})
	}
}

func TestHandleFingerprint(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title              string
		cacheResponse      map[string][]api.Issuance
		cacheError         bool
		expectedStatus     int
		expectedContents   []string
		unexpectedContents []string
	}{
		{
			title: "FingerprintFound",
			cacheResponse: map[string][]api.Issuance{
				"example.com": {
					{Domains: []string{"example.com"}, CertSHA256: "abc123"},
					{Domains: []string{"example.com"}, CertSHA256: "def456"},
				},
			},
			expectedStatus:     http.StatusOK,
			expectedContents:   []string{"example.com", "abc123"},
			unexpectedContents: []string{"def456"},
		},
		{
			title: "FingerprintNotFound",
			cacheResponse: map[string][]api.Issuance{
				"example.com": {
					{Domains: []string{"example.com"}, CertSHA256: "def456"},
				},
			},
			expectedStatus:     http.StatusNotFound,
			unexpectedContents: []string{"example.com", "def456"},
		},
		{
			title:          "CacheError",
			cacheError:     true,
			expectedStatus: http.StatusInternalServerError,
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			mockCacher := mock_cacher.NewMockICacher(ctrl)
			if tc.cacheError {
				mockCacher.EXPECT().RetrieveAllIssuances(gomock.Any()).Return(nil, assert.AnError)
			} else {
				mockCacher.EXPECT().RetrieveAllIssuances(gomock.Any()).Return(tc.cacheResponse, nil)
			}

			req := httptest.NewRequest(http.MethodGet, "/v1/fingerprint/abc123", nil)
			w := httptest.NewRecorder()

			buf := new(bytes.Buffer)
			logger := slog.New(slog.NewJSONHandler(buf, nil))

			handler := &apiHandler{
				cacher: mockCacher,
				logger: logger,
			}

			mux := http.NewServeMux()
			mux.HandleFunc("GET "+fingerprintAPI, handler.handleFingerprint)
			mux.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
			body := w.Body.String()
			for _, content := range tc.expectedContents {
				assert.Contains(t, body, content)
			}
			for _, content := range tc.unexpectedContents {
				assert.NotContains(t, body, content)
			}
		})
	}
}

func TestHandleID(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title              string
		id                 string
		cacheResponse      map[string][]api.Issuance
		cacheError         bool
		cacheSkipped       bool
		expectedStatus     int
		expectedContents   []string
		unexpectedContents []string
	}{
		{
			title: "IDFound",
			id:    "12345",
			cacheResponse: map[string][]api.Issuance{
				"example.com": {
					{Domains: []string{"example.com"}, ID: 12345},
					{Domains: []string{"example.com"}, ID: 678901},
				},
			},
			expectedStatus:     http.StatusOK,
			expectedContents:   []string{"example.com", "12345"},
			unexpectedContents: []string{"678901"},
		},
		{
			title: "IDNotFound",
			id:    "12345",
			cacheResponse: map[string][]api.Issuance{
				"example.com": {
					{Domains: []string{"example.com"}, ID: 678182},
				},
			},
			expectedStatus:     http.StatusNotFound,
			unexpectedContents: []string{"example.com", "678182"},
		},
		{
			title:          "InvalidID",
			id:             "invalid",
			cacheSkipped:   true,
			expectedStatus: http.StatusBadRequest,
		},
		{
			title:          "CacheError",
			id:             "12345",
			cacheError:     true,
			expectedStatus: http.StatusInternalServerError,
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			mockCacher := mock_cacher.NewMockICacher(ctrl)
			if !tc.cacheSkipped {
				if tc.cacheError {
					mockCacher.EXPECT().RetrieveAllIssuances(gomock.Any()).Return(nil, assert.AnError)
				} else {
					mockCacher.EXPECT().RetrieveAllIssuances(gomock.Any()).Return(tc.cacheResponse, nil)
				}
			}

			req := httptest.NewRequest(http.MethodGet, "/v1/id/"+tc.id, nil)
			w := httptest.NewRecorder()

			buf := new(bytes.Buffer)
			logger := slog.New(slog.NewJSONHandler(buf, nil))

			handler := &apiHandler{
				cacher: mockCacher,
				logger: logger,
			}

			mux := http.NewServeMux()
			mux.HandleFunc("GET "+idAPI, handler.handleID)
			mux.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
			body := w.Body.String()
			for _, content := range tc.expectedContents {
				assert.Contains(t, body, content)
			}
			for _, content := range tc.unexpectedContents {
				assert.NotContains(t, body, content)
			}
		})
	}
}

func TestRenderResponse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title          string
		payload        any
		htmlTemplate   string
		acceptHeader   string
		expectedBody   []string
		unexpectedBody []string
		expectedStatus int
	}{
		{
			title: "JSONResponse",
			payload: api.Issuance{
				Domains:    []string{"example.com"},
				CertSHA256: "abc123",
			},
			htmlTemplate:   domainHTMLTemplate,
			acceptHeader:   "application/json",
			expectedBody:   []string{`"example.com"`, `"abc123"`},
			unexpectedBody: []string{"<html>"},
			expectedStatus: http.StatusOK,
		},
		{
			title:          "InvalidJSONPayload",
			payload:        make(chan int),
			htmlTemplate:   domainHTMLTemplate,
			acceptHeader:   "application/json",
			unexpectedBody: []string{"<html>"},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			title: "HTMLResponse",
			payload: []api.Issuance{
				{
					Domains:    []string{"example.com", "www.example.com"},
					CertSHA256: "abc123",
					ID:         1,
					NotBefore:  "2024-01-01T00:00:00Z",
					NotAfter:   "2024-12-31T23:59:59Z",
					Issuer: api.Issuer{
						Name: "Example CA",
					},
				},
			},
			htmlTemplate:   domainHTMLTemplate,
			acceptHeader:   "text/html",
			expectedBody:   []string{"<html>", "example.com", "abc123", "Example CA"},
			expectedStatus: http.StatusOK,
		},
		{
			title: "TemplateError",
			payload: api.Issuance{
				Domains:    []string{"example.com", "www.example.com"},
				CertSHA256: "abc123",
				ID:         1,
				NotBefore:  "2024-01-01T00:00:00Z",
				NotAfter:   "2024-12-31T23:59:59Z",
				Issuer: api.Issuer{
					Name: "Example CA",
				},
			},
			htmlTemplate:   domainHTMLTemplate,
			acceptHeader:   "text/html",
			unexpectedBody: []string{"<html>", "example.com", "abc123", "Example CA"},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			title:          "TemplateParseError",
			htmlTemplate:   "{{if}}",
			acceptHeader:   "text/html",
			unexpectedBody: []string{"<html>", "example.com", "abc123", "Example CA"},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/dummy", nil)
			req.Header.Set("Accept", tc.acceptHeader)
			w := httptest.NewRecorder()

			buf := new(bytes.Buffer)
			logger := slog.New(slog.NewJSONHandler(buf, nil))

			handler := &apiHandler{
				logger: logger,
			}

			handler.renderResponse(w, req, tc.payload, tc.htmlTemplate)
			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
			if tc.expectedStatus == http.StatusOK {
				assert.Equal(t, tc.acceptHeader, resp.Header.Get("Content-Type"))
			}
			body := w.Body.String()
			for _, content := range tc.expectedBody {
				assert.Contains(t, body, content)
			}
			for _, content := range tc.unexpectedBody {
				assert.NotContains(t, body, content)
			}
		})
	}
}

func TestNewServer(t *testing.T) {
	t.Parallel()
	fs := afero.NewMemMapFs()
	config := &config.CacheConfig{}
	buf := new(bytes.Buffer)
	logger := slog.New(slog.NewJSONHandler(buf, nil))

	server := NewServer(":8080", fs, config, logger)
	assert.NotNil(t, server)
	assert.Equal(t, ":8080", server.Addr)
}
