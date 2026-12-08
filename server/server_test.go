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
	"github.com/justinas/alice"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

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
			mux.Handle("GET "+domainAPI, alice.New(handler.setContentType).ThenFunc(handler.handleDomain))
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
		cacheResponse      []api.Issuance
		cacheError         bool
		expectedStatus     int
		expectedContents   []string
		unexpectedContents []string
	}{
		{
			title: "FingerprintFound",
			cacheResponse: []api.Issuance{
				{Domains: []string{"example.com"}, CertSHA256: "abc123"},
				{Domains: []string{"example.com"}, CertSHA256: "def456"},
			},
			expectedStatus:     http.StatusOK,
			expectedContents:   []string{"example.com", "abc123"},
			unexpectedContents: []string{"def456"},
		},
		{
			title:              "FingerprintNotFound",
			cacheResponse:      []api.Issuance{{Domains: []string{"example.com"}, CertSHA256: "def456"}},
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
				mockCacher.EXPECT().RetrieveIssuances(gomock.Any(), "example.com").Return(nil, assert.AnError)
			} else {
				mockCacher.EXPECT().RetrieveIssuances(gomock.Any(), "example.com").Return(tc.cacheResponse, nil)
			}

			req := httptest.NewRequest(http.MethodGet, "/v1/fingerprint/example.com/abc123", nil)
			w := httptest.NewRecorder()

			buf := new(bytes.Buffer)
			logger := slog.New(slog.NewJSONHandler(buf, nil))

			handler := &apiHandler{
				cacher: mockCacher,
				logger: logger,
			}

			mux := http.NewServeMux()
			mux.Handle("GET "+fingerprintAPI, alice.New(handler.setContentType).ThenFunc(handler.handleFingerprint))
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
