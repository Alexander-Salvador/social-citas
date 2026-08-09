// OVAV cPanel v5.0 — Shared types and helpers.
//
// Package main, stdlib-only. No external dependencies.
// Repo root detection, JSON response helpers, CORS, MIME types.

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ── Build metadata (injected at compile time via -ldflags) ────────────────────

var (
	Version   = "2.1.0"
	Build     = "cPanel v2.1 — Go Runtime"
	GitBranch = "unknown"
	GitSHA    = "unknown"
	BuildTime = "unknown"
)

// ── Repo root ─────────────────────────────────────────────────────────────────

// RepoRoot is the absolute path to the OVAV repository root.
// Detected at startup by walking up from the binary's directory.
var RepoRoot string

func init() {
	RepoRoot = findRepoRoot()
}

func findRepoRoot() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		for range 10 {
			if _, err := os.Stat(filepath.Join(dir, ".ovav")); err == nil {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	cwd, _ := os.Getwd()
	return cwd
}

// ── MIME types for static file serving ────────────────────────────────────────

var mimeTypes = map[string]string{
	".js":    "application/javascript",
	".css":   "text/css",
	".html":  "text/html; charset=utf-8",
	".json":  "application/json",
	".png":   "image/png",
	".svg":   "image/svg+xml",
	".ico":   "image/x-icon",
	".woff2": "font/woff2",
	".map":   "application/json",
}

// ── JSON response helpers ─────────────────────────────────────────────────────

func sendJSON(w http.ResponseWriter, data interface{}, code int) {
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"json marshal failed"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(body)))
	w.WriteHeader(code)
	w.Write(body)
}

func sendOK(w http.ResponseWriter, data interface{}) {
	sendJSON(w, data, http.StatusOK)
}

func sendError(w http.ResponseWriter, msg string, code int) {
	sendJSON(w, map[string]string{"error": msg}, code)
}

// ── CORS — Production hardening: restricted origins, not wildcard ──────────────

// allowedOrigins lists origins permitted to access the cPanel API.
// In production, this should be set via CPANEL_ALLOWED_ORIGINS env var
// (comma-separated). Default: localhost + ovav.dev domains.
var allowedOrigins map[string]bool

func init() {
	allowedOrigins = map[string]bool{
		"http://localhost:3000":     true,
		"http://localhost:5173":     true,
		"https://d678beea.ovav.dev": true,
		"https://docs.ovav.dev":     true,
		"https://status.ovav.dev":   true,
		"https://ovav.dev":          true,
	}
	if extra := os.Getenv("CPANEL_ALLOWED_ORIGINS"); extra != "" {
		for _, origin := range strings.Split(extra, ",") {
			origin = strings.TrimSpace(origin)
			if origin != "" {
				allowedOrigins[origin] = true
			}
		}
	}
}

// isOriginAllowed checks if the request Origin header matches an allowed origin.
func isOriginAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true // same-origin requests, browser extensions, curl
	}
	return allowedOrigins[origin]
}

// setCORSHeader sets the appropriate Access-Control-Allow-Origin header.
// Uses the request's Origin if allowed; falls back to the first configured origin.
func setCORSHeader(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && allowedOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	} else {
		w.Header().Set("Access-Control-Allow-Origin", "https://d678beea.ovav.dev")
	}
}
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setCORSHeader(w, r)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ── Query helper ──────────────────────────────────────────────────────────────

func queryParam(r *http.Request, key, def string) string {
	if v := r.URL.Query().Get(key); v != "" {
		return v
	}
	return def
}

// ── Path helpers ──────────────────────────────────────────────────────────────

// joinPath joins repo root with relative path.
func joinPath(parts ...string) string {
	return filepath.Join(append([]string{RepoRoot}, parts...)...)
}

// fileExists checks if a path exists and is a regular file.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// dirExists checks if a path exists and is a directory.
func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// readFile reads a file as string, returns empty on error.
func readFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}
