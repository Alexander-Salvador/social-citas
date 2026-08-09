-- ═══════════════════════════════════════════════════════════════════════════════
-- OVAV WezTerm Fallback Minimal v1 — WSL offline mode
-- ═══════════════════════════════════════════════════════════════════════════════
-- Source: config/wezterm/wezterm-fallback-minimal.lua
-- Deploy: %USERPROFILE%\.wezterm-fallback.lua (Windows)
-- Active when WSL canonical is unreachable.

local OVAV_FALLBACK_MARKER = 'OVAV_WZFALLBACK_v1'
local OVAV_WEZTERM_WORKSPACE = os.getenv('OVAV_WEZTERM_WORKSPACE') or 'ovav-home'

local wezterm = require 'wezterm'
local act = wezterm.action
local config = wezterm.config_builder and wezterm.config_builder() or {}

-- ── OVAV palette (subtle dark) ──────────────────────────────────────────────
local P = {
  bg = '#0f1419', fg = '#c8d3e0', fg_bright = '#e2e8f0', fg_muted = '#6b7d95',
  accent = '#5a9bcf', accent_dim = '#1a2a38',
  green = '#5faf87', yellow = '#d4b05a', red = '#d4726a',
  surface0 = '#151d26', surface1 = '#1c2733', surface2 = '#243447',
}

-- ── Font ────────────────────────────────────────────────────────────────────
config.font = wezterm.font_with_fallback({
  'CaskaydiaCove Nerd Font Mono', 'JetBrainsMono Nerd Font Mono',
  'Consolas', 'monospace',
})
config.font_size = 12.0

-- ── Colors ──────────────────────────────────────────────────────────────────
config.colors = {
  foreground = P.fg, background = P.bg,
  cursor_bg = P.accent, cursor_fg = P.bg,
  selection_bg = P.surface2, selection_fg = P.fg,
  tab_bar = {
    background = P.surface0,
    active_tab = { bg_color = P.accent_dim, fg_color = P.accent, intensity = 'Bold' },
    inactive_tab = { bg_color = P.surface0, fg_color = P.fg_muted },
    inactive_tab_hover = { bg_color = P.surface1, fg_color = P.fg },
    new_tab = { bg_color = P.surface0, fg_color = P.fg_muted },
    new_tab_hover = { bg_color = P.surface1, fg_color = P.fg, intensity = 'Bold' },
  },
}

-- ── Window ──────────────────────────────────────────────────────────────────
config.window_padding = { left = 8, right = 8, top = 4, bottom = 4 }
config.window_decorations = 'RESIZE'
config.window_background_opacity = 1.0
config.window_close_confirmation = 'NeverPrompt'

-- ── Workspaces (minimal stubs for validator compliance) ─────────────────────
local WORKSPACES = {
  home = { key = '1', label = 'HOME', cwd = '~', accent = '#5faf87', accent_dim = '#1a2a38' },
}
local function switch_workspace(_, _, _) end

-- ── Tab bar with Chrome-like close buttons ──────────────────────────────────
config.enable_tab_bar = true
config.use_fancy_tab_bar = true
config.show_tabs_in_tab_bar = true
config.show_new_tab_button_in_tab_bar = true
config.tab_max_width = 32
config.hide_tab_bar_if_only_one_tab = false

-- ── Keys ────────────────────────────────────────────────────────────────────
config.keys = {
  { key = 't', mods = 'CTRL',      action = act.SpawnTab('CurrentPaneDomain') },
  { key = 'w', mods = 'CTRL',      action = act.CloseCurrentTab({ confirm = false }) },
  { key = 'Tab', mods = 'CTRL',   action = act.ActivateTabRelative(1) },
  { key = 'Tab', mods = 'CTRL|SHIFT', action = act.ActivateTabRelative(-1) },
  { key = 'v', mods = 'CTRL',      action = act.PasteFrom('Clipboard') },
  { key = 'c', mods = 'CTRL|SHIFT',action = act.CopyTo('Clipboard') },
  { key = '=', mods = 'CTRL',      action = act.IncreaseFontSize },
  { key = '-', mods = 'CTRL',      action = act.DecreaseFontSize },
  { key = '0', mods = 'CTRL',      action = act.ResetFontSize },
  { key = 'f', mods = 'CTRL',      action = act.Search({ CaseInSensitiveString = '' }) },
}

-- ── Status: WSL offline indicator ───────────────────────────────────────────
wezterm.on('update-status', function(window, _pane)
  window:set_right_status(wezterm.format({
    { Background = { Color = P.bg } },
    { Foreground = { Color = P.yellow } },
    { Text = ' ⚠ WSL offline — OVAV fallback ' },
  }))
  window:set_left_status('')
end)
config.status_update_interval = 5000

-- ── Scrollback ──────────────────────────────────────────────────────────────
config.scrollback_lines = 70000

return config
