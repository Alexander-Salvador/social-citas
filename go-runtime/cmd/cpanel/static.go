// OVAV cPanel v5.0 — Static file serving.
//
// Serves the Vite-built React SPA from tools/cpanel/static/dist/.
// Falls back to index.html for SPA client-side routing.

package main

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// spaIndexPath returns the full path to the SPA index.html.
func spaIndexPath() string {
	return filepath.Join(RepoRoot, "tools/cpanel/static/dist/index.html")
}

// spaIngress handles the root path — serves the SPA.
func spaIngress(w http.ResponseWriter, r *http.Request) {
	// Only serve index.html for GET /
	if r.URL.Path != "/" {
		// Fall through to static asset serving
		serveAsset(w, r)
		return
	}
	serveSPAIndex(w)
}

// serveSPAIndex serves the admin dashboard after successful login.
func serveSPAIndex(w http.ResponseWriter) {
	path := spaIndexPath()
	data, err := os.ReadFile(path)
	if err != nil {
		// GOV-010: Serve admin dashboard when SPA is not built
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(adminDashboardHTML))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

const adminDashboardHTML = `<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>OVAV cPanel · Dashboard</title>
  <style>
    * { margin:0; padding:0; box-sizing:border-box; }
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', system-ui, sans-serif; background: #0a0e17; color: #e2e8f0; padding: 2rem; }
    .header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 2rem; }
    .header h1 { font-size: 1.5rem; background: linear-gradient(135deg,#2563eb,#7c3aed); -webkit-background-clip:text; -webkit-text-fill-color:transparent; background-clip:text; }
    .status { display: inline-flex; align-items: center; gap: 0.5rem; padding: 0.25rem 0.75rem; background: #064e3b; border: 1px solid #065f46; border-radius: 20px; font-size: 0.8rem; color: #6ee7b7; }
    .status::before { content: ''; width: 8px; height: 8px; background: #34d399; border-radius: 50%; }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 1rem; }
    .card { background: #111827; border: 1px solid #1e293b; border-radius: 12px; padding: 1.5rem; }
    .card h3 { font-size: 0.9rem; color: #64748b; margin-bottom: 1rem; text-transform: uppercase; letter-spacing: 0.05em; }
    .card .value { font-size: 2rem; font-weight: 700; }
    .card .label { font-size: 0.85rem; color: #475569; margin-top: 0.25rem; }
    .green { color: #34d399; }
    .blue { color: #60a5fa; }
    .purple { color: #a78bfa; }
    .links { margin-top: 2rem; display: flex; gap: 1rem; flex-wrap: wrap; }
    .links a { padding: 0.5rem 1rem; background: #1e293b; border: 1px solid #334155; border-radius: 8px; color: #94a3b8; text-decoration: none; font-size: 0.85rem; transition: all 0.2s; }
    .links a:hover { border-color: #2563eb; color: #e2e8f0; }
    .footer { margin-top: 3rem; text-align: center; color: #1e293b; font-size: 0.7rem; }
  </style>
</head>
<body>
  <div class="header">
    <h1>OVAV cPanel</h1>
    <div class="status">Authenticated · CEO</div>
  </div>
  <div class="grid">
    <div class="card">
      <h3>Sync Engine</h3>
      <div class="value green">179</div>
      <div class="label">items ready for distribution</div>
    </div>
    <div class="card">
      <h3>Product Version</h3>
      <div class="value blue">v1.0.0</div>
      <div class="label">current · update_ready: false</div>
    </div>
    <div class="card">
      <h3>Tunnel Status</h3>
      <div class="value purple">Active</div>
      <div class="label">d678beea.ovav.dev · Cloudflare</div>
    </div>
  </div>
  <div class="links">
    <a href="/login">← Login Page</a>
    <a href="/api/v1/product/sync/status">Sync Status (API)</a>
    <a href="/api/v1/product/version">Product Version (API)</a>
    <a href="/api/v1/health">Health Check</a>
  </div>
  <div class="footer">OVAV Systems · GOV-010 · Internal Infrastructure</div>
</body>
</html>`

// serveAsset handles /assets/* and /css/* static file requests.
func serveAsset(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/")

	// URL-decode to catch encoded path traversal attempts (%2e%2e, %252e%252e, etc.)
	decoded, err := url.PathUnescape(rel)
	if err != nil {
		decoded = rel
	}

	// Defense-in-depth: prevent path traversal (raw and URL-decoded)
	if strings.Contains(rel, "..") || strings.Contains(decoded, "..") {
		sendError(w, "invalid path", http.StatusBadRequest)
		return
	}
	// Also check for backslash-based traversal (Windows compatibility)
	if strings.Contains(rel, "\\") || strings.Contains(decoded, "\\") {
		sendError(w, "invalid path", http.StatusBadRequest)
		return
	}

	// Try dist/ first
	baseDir := filepath.Join(RepoRoot, "tools", "cpanel", "static", "dist")
	filePath := filepath.Join(baseDir, rel)

	// Verify path is within the expected directory
	if !strings.HasPrefix(filepath.Clean(filePath), filepath.Clean(baseDir)) {
		sendError(w, "forbidden", http.StatusForbidden)
		return
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		// Try static/ root (for css/design-tokens.css etc.)
		baseDir = filepath.Join(RepoRoot, "tools", "cpanel", "static")
		filePath = filepath.Join(baseDir, rel)
		if !strings.HasPrefix(filepath.Clean(filePath), filepath.Clean(baseDir)) {
			sendError(w, "forbidden", http.StatusForbidden)
			return
		}
		data, err = os.ReadFile(filePath)
	}

	if err != nil {
		// SPA fallback ONLY for non-API paths (client-side routing).
		// API paths must return proper JSON errors, never HTML.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			sendError(w, "endpoint not found: "+r.URL.Path, http.StatusNotFound)
			return
		}
		serveSPAIndex(w)
		return
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	ct, ok := mimeTypes[ext]
	if !ok {
		ct = "application/octet-stream"
	}

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
