/*
 * Copyright (c) 2025 KAnggara75
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * See <https://www.gnu.org/licenses/gpl-3.0.html>.
 *
 * @author KAnggara75
 * @project conflect middleware
 */

package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestAuthMiddleware(t *testing.T) {
	cfg := AuthConfig{Token: "secret-token"}
	mw := AuthMiddleware(cfg)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))

	t.Run("Missing Authorization Header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("Invalid Authorization Prefix", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Basic secret-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("Invalid Token Value", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer wrong-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("Valid Authorization Header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer secret-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})
}

func TestVerifySignature(t *testing.T) {
	cfg := AuthConfig{Token: "secret-key"}
	mw := VerifySignature(cfg)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	body := []byte(`{"ref":"refs/heads/main"}`)

	t.Run("Missing Signature Header", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("Invalid Signature Header Prefix", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
		req.Header.Set("X-Hub-Signature-256", "sha1=invalid")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("Invalid HMAC Signature", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
		req.Header.Set("X-Hub-Signature-256", "sha256=1234567890abcdef")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("Valid HMAC Signature", func(t *testing.T) {
		mac := hmac.New(sha256.New, []byte("secret-key"))
		mac.Write(body)
		signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))

		var downstreamBody []byte
		mwCopy := VerifySignature(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			downstreamBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
		req.Header.Set("X-Hub-Signature-256", signature)
		rec := httptest.NewRecorder()
		mwCopy.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
		if !bytes.Equal(downstreamBody, body) {
			t.Errorf("expected downstream body %q, got %q", body, downstreamBody)
		}
	})

	t.Run("Body Read Error", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/webhook", errReader{})
		req.Header.Set("X-Hub-Signature-256", "sha256=anything")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", rec.Code)
		}
	})
}

func TestRateLimitMiddleware(t *testing.T) {
	mw := RateLimitMiddleware(2, time.Minute)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"

	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req)
	if rec1.Code != http.StatusOK {
		t.Errorf("request 1 expected 200, got %d", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusOK {
		t.Errorf("request 2 expected 200, got %d", rec2.Code)
	}

	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req)
	if rec3.Code != http.StatusTooManyRequests {
		t.Errorf("request 3 expected 429, got %d", rec3.Code)
	}
}

func TestChainAndLogging(t *testing.T) {
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	chained := Chain(finalHandler, Logging)

	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "127.0.0.1:8080"
	rec := httptest.NewRecorder()

	chained.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		expectedIP string
	}{
		{
			name: "CF-Connecting-IP takes highest priority (Cloudflare proxy)",
			headers: map[string]string{
				"CF-Connecting-IP": "103.21.244.2",
				"X-Forwarded-For":  "10.42.0.55",
				"X-Real-IP":        "10.42.0.55",
			},
			remoteAddr: "10.42.0.55:52362",
			expectedIP: "103.21.244.2",
		},
		{
			name: "True-Client-IP takes priority when CF-Connecting-IP absent",
			headers: map[string]string{
				"True-Client-IP":  "103.21.244.3",
				"X-Forwarded-For": "10.42.0.55",
			},
			remoteAddr: "10.42.0.55:52362",
			expectedIP: "103.21.244.3",
		},
		{
			name: "single X-Forwarded-For",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.195",
			},
			remoteAddr: "10.42.0.55:52362",
			expectedIP: "203.0.113.195",
		},
		{
			name: "multiple X-Forwarded-For picks first",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.195, 10.42.0.55, 10.43.0.1",
			},
			remoteAddr: "10.42.0.55:52362",
			expectedIP: "203.0.113.195",
		},
		{
			name: "empty X-Forwarded-For falls back to X-Real-IP",
			headers: map[string]string{
				"X-Forwarded-For": "",
				"X-Real-IP":       "198.51.100.17",
			},
			remoteAddr: "10.42.0.55:52362",
			expectedIP: "198.51.100.17",
		},
		{
			name: "only X-Real-IP present",
			headers: map[string]string{
				"X-Real-IP": "198.51.100.17",
			},
			remoteAddr: "10.42.0.55:52362",
			expectedIP: "198.51.100.17",
		},
		{
			name:       "fallback to RemoteAddr with port",
			headers:    map[string]string{},
			remoteAddr: "10.42.0.1:44220",
			expectedIP: "10.42.0.1",
		},
		{
			name:       "fallback to RemoteAddr without port",
			headers:    map[string]string{},
			remoteAddr: "10.42.0.1",
			expectedIP: "10.42.0.1",
		},
		{
			name: "spaces in X-Forwarded-For handled cleanly",
			headers: map[string]string{
				"X-Forwarded-For": "   192.0.2.1   , 10.0.0.1 ",
			},
			remoteAddr: "127.0.0.1:8080",
			expectedIP: "192.0.2.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = tt.remoteAddr
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}

			actualIP := GetClientIP(req)
			if actualIP != tt.expectedIP {
				t.Errorf("GetClientIP() = %q, expected %q", actualIP, tt.expectedIP)
			}
		})
	}
}
