/*
 * Copyright (c) 2025 KAnggara75
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * @author KAnggara75
 * @project conflect middleware
 */

package middleware

import (
	"net"
	"net/http"
	"strings"
)

// GetClientIP extracts the real client IP from reverse proxy headers
// (CF-Connecting-IP, True-Client-IP, X-Forwarded-For, X-Real-IP) or falls back to RemoteAddr.
// If RemoteAddr contains a port, it is stripped.
func GetClientIP(r *http.Request) string {
	// 1. Check Cloudflare direct client IP headers
	// Cloudflare sets CF-Connecting-IP as the canonical single client IP
	if cfIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cfIP != "" {
		return cfIP
	}

	// 2. Check Akamai / Enterprise Cloudflare True-Client-IP
	if trueIP := strings.TrimSpace(r.Header.Get("True-Client-IP")); trueIP != "" {
		return trueIP
	}

	// 3. Check X-Forwarded-For (Traefik, Cloudflare, AWS ALB, Nginx)
	// Can be comma-separated: "client, proxy1, proxy2"
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		clientIP := strings.TrimSpace(parts[0])
		if clientIP != "" {
			return clientIP
		}
	}

	// 4. Check X-Real-IP
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}

	// 5. Fallback to RemoteAddr (strip port if present)
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
