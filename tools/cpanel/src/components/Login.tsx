import { useState, useEffect } from 'react';
import { API_BASE } from '../config';

interface OAuthProvider {
  provider: string;
  client_id: string;
  redirect_uri: string;
}

interface AuthConfig {
  methods: string[];
  oauth: OAuthProvider[];
  has_oauth: boolean;
}

interface LoginProps {
  onLogin: (token: string, role: string, email: string) => void;
}

export default function Login({ onLogin }: LoginProps) {
  const [token, setToken] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [oauthConfig, setOauthConfig] = useState<AuthConfig | null>(null);
  const [activeTab, setActiveTab] = useState<'oauth' | 'token'>('oauth');

  useEffect(() => {
    // Fetch auth config to see which OAuth providers are available
    fetch(`${API_BASE}/api/v1/auth/config`)
      .then(r => r.json())
      .then((cfg: AuthConfig) => {
        setOauthConfig(cfg);
        if (!cfg.has_oauth) setActiveTab('token');
      })
      .catch(() => setActiveTab('token'));
  }, []);

  const handleTokenSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (token.trim().length < 4) {
      setError('Token must be at least 4 characters');
      return;
    }
    setLoading(true);
    try {
      const r = await fetch(`${API_BASE}/api/v1/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ token: token.trim() }),
      });
      if (!r.ok) { setError('Invalid token'); return; }
      const data = await r.json();
      localStorage.setItem('ovav_cpanel_token', data.token);
      localStorage.setItem('ovav_cpanel_role', data.role);
      localStorage.setItem('ovav_cpanel_email', data.email);
      onLogin(data.token, data.role, data.email);
    } catch {
      setError('Connection failed');
    } finally {
      setLoading(false);
    }
  };

  const handleDevSkip = () => {
    localStorage.setItem('ovav_cpanel_token', 'dev');
    localStorage.setItem('ovav_cpanel_role', 'viewer');
    localStorage.setItem('ovav_cpanel_email', 'dev@localhost');
    onLogin('dev', 'viewer', 'dev@localhost');
  };

  const handleOAuth = (provider: string) => {
    const prov = oauthConfig?.oauth.find(p => p.provider === provider);
    if (!prov) return;

    // Generate CSRF state token (SPA-side, verified on callback)
    const state = crypto.randomUUID();
    localStorage.setItem('ovav_oauth_provider', provider);
    localStorage.setItem('ovav_oauth_state', state);

    // Build OAuth URL
    let authUrl = '';
    if (provider === 'google') {
      const params = new URLSearchParams({
        client_id: prov.client_id,
        redirect_uri: prov.redirect_uri,
        response_type: 'code',
        scope: 'openid email profile',
        access_type: 'offline',
        prompt: 'consent',
        state,
      });
      authUrl = `https://accounts.google.com/o/oauth2/v2/auth?${params}`;
    } else if (provider === 'github') {
      const params = new URLSearchParams({
        client_id: prov.client_id,
        redirect_uri: prov.redirect_uri,
        scope: 'read:user user:email',
        state,
      });
      authUrl = `https://github.com/login/oauth/authorize?${params}`;
    }

    if (authUrl) {
      window.location.href = authUrl;
    }
  };

  // Handle OAuth callback (when redirected back)
  useEffect(() => {
    const urlParams = new URLSearchParams(window.location.search);
    const code = urlParams.get('code');
    const state = urlParams.get('state');
    const provider = localStorage.getItem('ovav_oauth_provider');
    const savedState = localStorage.getItem('ovav_oauth_state');

    // CSRF: verify state matches what we sent
    if (code && provider && state && state === savedState) {
      localStorage.removeItem('ovav_oauth_provider');
      localStorage.removeItem('ovav_oauth_state');
      setLoading(true);
      // Clean URL
      window.history.replaceState({}, '', window.location.pathname);

      fetch(`${API_BASE}/api/v1/auth/oauth/${provider}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ code }),
      })
        .then(r => r.json())
        .then(data => {
          if (data.token) {
            localStorage.setItem('ovav_cpanel_token', data.token);
            localStorage.setItem('ovav_cpanel_role', data.role);
            localStorage.setItem('ovav_cpanel_email', data.email);
            onLogin(data.token, data.role, data.email);
          } else {
            setError(data.error || 'OAuth failed');
          }
        })
        .catch(() => setError('OAuth connection failed'))
        .finally(() => setLoading(false));
    }
  }, []);

  const hasOAuth = oauthConfig?.has_oauth ?? false;

  return (
    <div className="login-container">
      <div className="login-card">
        <div className="login-logo">
          <span className="login-icon">{'\u2699'}</span>
          <h1>OVAV cPanel</h1>
          <div className="login-ver">v5.0 · Go Native Runtime</div>
        </div>

        {loading ? (
          <div style={{ padding: '20px 0', textAlign: 'center' }}>
            <div className="spinner" /> <span style={{ color: 'var(--text-secondary)', fontSize: 14 }}>Authenticating...</span>
          </div>
        ) : hasOAuth ? (
          <>
            {/* OAuth Tabs */}
            <div className="auth-tabs">
              <button
                className={`auth-tab ${activeTab === 'oauth' ? 'active' : ''}`}
                onClick={() => setActiveTab('oauth')}
              >OAuth</button>
              <button
                className={`auth-tab ${activeTab === 'token' ? 'active' : ''}`}
                onClick={() => setActiveTab('token')}
              >Token (Dev)</button>
            </div>

            {activeTab === 'oauth' && (
              <div className="oauth-buttons">
                {oauthConfig?.oauth.map(prov => (
                  <button
                    key={prov.provider}
                    className={`oauth-btn oauth-${prov.provider}`}
                    onClick={() => handleOAuth(prov.provider)}
                  >
                    <span className="oauth-icon">
                      {prov.provider === 'google' ? 'G' : '\u2328'}
                    </span>
                    Sign in with {prov.provider === 'google' ? 'Google' : 'GitHub'}
                  </button>
                ))}
              </div>
            )}
          </>
        ) : null}

        {/* Token auth (always available, hidden behind tab when OAuth present) */}
        {(!hasOAuth || activeTab === 'token') && (
          <form onSubmit={handleTokenSubmit} className="login-form">
            <label htmlFor="token">Access Token</label>
            <input
              id="token"
              type="password"
              value={token}
              onChange={e => { setToken(e.target.value); setError(''); }}
              placeholder="Enter access token…"
              autoFocus={!hasOAuth}
            />
            {error && <div className="login-error">{error}</div>}
            <button type="submit" className="btn-primary" disabled={loading}>
              {loading ? '...' : 'Access cPanel'}
            </button>
          </form>
        )}

        <div className="login-footer">
          <button onClick={handleDevSkip} className="btn-link">Skip (dev mode)</button>
          <span className="text-muted">d678beea.ovav.dev</span>
        </div>
      </div>
    </div>
  );
}
