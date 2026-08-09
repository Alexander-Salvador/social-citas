-- ╔══════════════════════════════════════════════════════════════════════════════╗
-- ║           OVAV WEZTERM FALLBACK — WINDOWS LOCAL (v2.0.0)                  ║
-- ║        %USERPROFILE%\.wezterm-fallback.lua · Full OVAV Theme              ║
-- ╚══════════════════════════════════════════════════════════════════════════════╝
--
-- FULL OVAV FALLBACK — no WSL dependency.
-- This config loads when the canonical WSL config is unreachable.
-- Contains complete OVAV visual theme + full keybindings + tabs + clipboard.
--
-- Canonical source: .ovav/visual/wezterm/wezterm-fallback-full.lua
-- Proxy source:     .ovav/source/configs/wezterm/ovav-windows-loader.wezterm.lua

local wezterm = require 'wezterm'
local act = wezterm.action
local config = wezterm.config_builder and wezterm.config_builder() or {}

-- ═══════════════════════════════════════════════════════════════════════════════
-- OVAV PALETTE v2.0.0 — eye-friendly, bajo contraste, sesiones largas
-- ═══════════════════════════════════════════════════════════════════════════════
config.colors = {
  foreground = '#d4d4d4',
  background = '#242424',
  cursor_bg = '#d4d4d4',
  cursor_border = '#d4d4d4',
  cursor_fg = '#242424',
  selection_bg = '#454545',
  selection_fg = '#e8e8e8',
  scrollbar_thumb = '#454545',
 ansi = {
    '#242424', '#d4756b', '#7eb77f', '#c4a65a',
    '#6d9bc3', '#c47d8a', '#5a7d8a', '#d4d4d4',
  },
  brights = {
    '#383838', '#d4756b', '#7eb77f', '#c4a65a',
    '#6d9bc3', '#c47d8a', '#6d9b8e', '#d4d4d4',
  },
  indexed = { [16] = '#7eb77f', [17] = '#d4a85c' },
  compose_cursor = '#c47d8a',
}

config.window_frame = {
  border_left_width = '0.3cell',
  border_right_width = '0.3cell',
  border_bottom_height = '0.25term',
  border_top_height = '0.25term',
  border_idle_time = 500,
 vor普及paness_inactive = '#454545',
  vorpanes_active_border = '#6d9bc3',
 vorpanes_inactive_border = '#383838',
  tab_bar = {
    background = '#242424',
    active_tab = {
      bg_color = '#2d2d2d',
      fg_color = '#e8e8e8',
      intensity = 'Bold',
    },
    inactive_tab = {
      bg_color = '#2d2d2d',
      fg_color = '#707070',
    },
    inactive_tab_hover = {
      bg_color = '#383838',
      fg_color = '#a0a0a0',
    },
    new_tab = {
      bg_color = '#2d2d2d',
      fg_color = '#707070',
    },
    new_tab_hover = {
      bg_color = '#383838',
      fg_color = '#a0a0a0',
    },
  },
}

-- ═══════════════════════════════════════════════════════════════════════════════
-- FONTS & APPEARANCE
-- ═══════════════════════════════════════════════════════════════════════════════
config.font = wezterm.font('CaskaydiaCove Nerd Font Mono', { weight = 'Regular' })
config.font_size = 11.0
config.line_height = 1.2
config.cell_width = 1.0
config.window_padding = { left = 4, right = 4, top = 4, bottom = 4 }
config.hide_tab_bar_if_only_one_tab = false
config.tab_bar_at_bottom = false
config.use_fancy_tab_bar = true
config.fancy_tab_bar_show_on_windows = true
config.enable_tab_bar = true
config.window_decorations = 'RESIZE'
config.adjust_window_size_when_changing_font_size = false
config.max_fps = 60
config.animation_fps = 60
config.cursor_blink_rate = 800
config.cursor_style = 'BlinkingBlock'
config.cursor_thickness = '1pt'
config.enable_scroll_bar = false
config.min_scrollback = 2000
config.ignore_zero_scrollback = true

-- ═══════════════════════════════════════════════════════════════════════════════
-- SHELL — Windows-native PowerShell (no WSL dependency)
-- ═══════════════════════════════════════════════════════════════════════════════
config.default_prog = { 'powershell.exe', '-NoLogo' }
config.default_domain = 'ComSpec'
config.use_mu_styles = true
config.bidi_rendering = 'Auto'

-- ═══════════════════════════════════════════════════════════════════════════════
-- MOUSE & SELECTION — full copy/paste support
-- ═══════════════════════════════════════════════════════════════════════════════
config.mouse_bindings = {
  { event = { Up = { streak = 1, button = 'Left' } }, mods = 'NONE', action = act.CompleteSelection('Clipboard') },
  { event = { Up = { streak = 2, button = 'Left' } }, mods = 'NONE', action = act.CompleteSelection('Clipboard') },
  { event = { Up = { streak = 3, button = 'Left' } }, mods = 'NONE', action = act.SelectAll },
  { event = { Down = { streak = 1, button = 'Left' } }, mods = 'CTRL', action = act.OpenLinkAtMouseCursor },
  { event = { Down = { streak = 1, button = { WheelUp = 1 } } }, mods = 'CTRL', action = act.IncreaseFontSize },
  { event = { Down = { streak = 1, button = { WheelDown = 1 } } }, mods = 'CTRL', action = act.DecreaseFontSize },
  { event = { Up = { streak = 1, button = 'Right' } }, mods = 'NONE', action = act.PasteFrom('Clipboard') },
}

-- ═══════════════════════════════════════════════════════════════════════════════
-- KEY BINDINGS — full OVAV layout adapted for Windows
-- ═══════════════════════════════════════════════════════════════════════════════
config.keys = {
  -- New tab / close tab
  { key = 't', mods = 'CTRL', action = act.SpawnTab('CurrentPaneDomain') },
  { key = 'w', mods = 'CTRL', action = act.CloseCurrentTab({ confirm = false }) },
  { key = 'F4', mods = 'CTRL', action = act.CloseCurrentTab({ confirm = false }) },

  -- Tab navigation
  { key = 'Tab', mods = 'CTRL', action = act.ActivateTabRelative(1) },
  { key = 'Tab', mods = 'CTRL|SHIFT', action = act.ActivateTabRelative(-1) },

  -- Clipboard
  { key = 'v', mods = 'CTRL', action = act.PasteFrom('Clipboard') },
  { key = 'c', mods = 'CTRL|SHIFT', action = act.CopyTo('Clipboard') },
  { key = 'Insert', mods = 'CTRL', action = act.CopyTo('Clipboard') },
  { key = 'Insert', mods = 'SHIFT', action = act.PasteFrom('Clipboard') },

  -- Splits — Alt+direction (same as canonical WSL config)
  { key = 's', mods = 'ALT', action = act.SplitPane({ direction = 'Down', size = { Percent = 50 } }) },
  { key = 'h', mods = 'ALT|SHIFT', action = act.SplitPane({ direction = 'Left', size = { Percent = 40 } }) },
  { key = 'j', mods = 'ALT|SHIFT', action = act.SplitPane({ direction = 'Down', size = { Percent = 50 } }) },
  { key = 'k', mods = 'ALT|SHIFT', action = act.SplitPane({ direction = 'Up', size = { Percent = 50 } }) },
  { key = 'l', mods = 'ALT|SHIFT', action = act.SplitPane({ direction = 'Right', size = { Percent = 40 } }) },
  { key = 'H', mods = 'ALT', action = act.SplitPane({ direction = 'Left', size = { Percent = 40 } }) },
  { key = 'J', mods = 'ALT', action = act.SplitPane({ direction = 'Down', size = { Percent = 50 } }) },
  { key = 'K', mods = 'ALT', action = act.SplitPane({ direction = 'Up', size = { Percent = 50 } }) },
  { key = 'L', mods = 'ALT', action = act.SplitPane({ direction = 'Right', size = { Percent = 40 } }) },

  -- Pane navigation — Alt+arrows
  { key = 'LeftArrow',  mods = 'ALT', action = act.ActivatePaneDirection('Left') },
  { key = 'RightArrow', mods = 'ALT', action = act.ActivatePaneDirection('Right') },
  { key = 'UpArrow',    mods = 'ALT', action = act.ActivatePaneDirection('Up') },
  { key = 'DownArrow',  mods = 'ALT', action = act.ActivatePaneDirection('Down') },

  -- Pane resize — Alt+Shift+arrows
  { key = 'LeftArrow',  mods = 'ALT|SHIFT', action = act.AdjustPaneSize({ 'Left', 4 }) },
  { key = 'RightArrow', mods = 'ALT|SHIFT', action = act.AdjustPaneSize({ 'Right', 4 }) },
  { key = 'UpArrow',    mods = 'ALT|SHIFT', action = act.AdjustPaneSize({ 'Up', 2 }) },
  { key = 'DownArrow',  mods = 'ALT|SHIFT', action = act.AdjustPaneSize({ 'Down', 2 }) },

  -- Zoom pane
  { key = 'Enter', mods = 'ALT', action = act.TogglePaneZoomState },

  -- Close pane
  { key = 'w', mods = 'ALT', action = act.CloseCurrentPane({ confirm = false }) },
  { key = 'x', mods = 'ALT', action = act.CloseCurrentPane({ confirm = false }) },

  -- Rotate panes
  { key = '.', mods = 'ALT', action = act.RotatePanes('Clockwise') },
  { key = ',', mods = 'ALT', action = act.RotatePanes('CounterClockwise') },

  -- Launcher / Search
  { key = 'p', mods = 'CTRL|SHIFT', action = act.ActivateCommandPalette },
  { key = ' ', mods = 'CTRL|SHIFT', action = act.QuickSelect },
  { key = 'f', mods = 'CTRL', action = act.Search({ CaseInSensitiveString = '' }) },
  { key = 'l', mods = 'ALT', action = act.ShowLauncher },

  -- Font size
  { key = '=', mods = 'CTRL', action = act.IncreaseFontSize },
  { key = '+', mods = 'CTRL', action = act.IncreaseFontSize },
  { key = '-', mods = 'CTRL', action = act.DecreaseFontSize },
  { key = '0', mods = 'CTRL', action = act.ResetFontSize },

  -- Focus mode (full screen terminal)
  { key = 'f', mods = 'ALT|SHIFT', action = act.ToggleFullScreen },

  -- Passthrough Ctrl+x
  { key = 'x', mods = 'CTRL', action = act.SendKey({ key = 'x', mods = 'CTRL' }) },

  -- Leader key — Ctrl+O
  { key = 'o', mods = 'CTRL', action = act.ActivateKeyTable({ name = 'leader', one_shot = false, prevent_fallback = true }) },
}

-- ═══════════════════════════════════════════════════════════════════════════════
-- LEADER KEY TABLE — Ctrl+O command mode (Zellij-style)
-- ═══════════════════════════════════════════════════════════════════════════════
config.key_tables = {
  leader = {
    { key = 'Escape', action = act.PopKeyTable },
    { key = 'o', mods = 'CTRL', action = act.PopKeyTable },

    -- Pane navigation
    { key = 'h', action = act.ActivatePaneDirection('Left') },
    { key = 'j', action = act.ActivatePaneDirection('Down') },
    { key = 'k', action = act.ActivatePaneDirection('Up') },
    { key = 'l', action = act.ActivatePaneDirection('Right') },
    { key = 'LeftArrow',  action = act.ActivatePaneDirection('Left') },
    { key = 'DownArrow',  action = act.ActivatePaneDirection('Down') },
    { key = 'UpArrow',    action = act.ActivatePaneDirection('Up') },
    { key = 'RightArrow', action = act.ActivatePaneDirection('Right') },

    -- Splits
    { key = 's', action = act.SplitPane({ direction = 'Down', size = { Percent = 50 } }) },
    { key = 'v', action = act.SplitPane({ direction = 'Right', size = { Percent = 40 } }) },
    { key = 'H', action = act.SplitPane({ direction = 'Left', size = { Percent = 40 } }) },
    { key = 'J', action = act.SplitPane({ direction = 'Down', size = { Percent = 50 } }) },
    { key = 'K', action = act.SplitPane({ direction = 'Up', size = { Percent = 50 } }) },
    { key = 'L', action = act.SplitPane({ direction = 'Right', size = { Percent = 40 } }) },

    -- Pane management
    { key = 'q', action = act.CloseCurrentPane({ confirm = false }) },
    { key = 'z', action = act.TogglePaneZoomState },
    { key = 'r', action = act.ActivateKeyTable({ name = 'resize', one_shot = false, replace_current = false, until_unknown = true }) },
    { key = 'R', action = act.RotatePanes('Clockwise') },

    -- Tab management
    { key = 'n', action = act.SpawnTab('CurrentPaneDomain') },
    { key = 'w', action = act.CloseCurrentTab({ confirm = false }) },
    { key = 'Tab', action = act.ActivateTabRelative(1) },
    { key = 'p', action = act.ActivateTabRelative(-1) },

    -- Clipboard
    { key = 'y', action = act.CopyTo('Clipboard') },
    { key = 'P', action = act.PasteFrom('Clipboard') },

    -- Search & launcher
    { key = '/', action = act.Search({ CaseInSensitiveString = '' }) },
    { key = ' ', action = act.ActivateCommandPalette },

    -- Font size
    { key = '=', action = act.IncreaseFontSize },
    { key = '-', action = act.DecreaseFontSize },
    { key = '0', action = act.ResetFontSize },

    -- Full screen
    { key = 'f', action = act.ToggleFullScreen },
  },

  resize = {
    { key = 'Escape', action = act.PopKeyTable },
    { key = 'h', action = act.AdjustPaneSize({ 'Left', 4 }) },
    { key = 'j', action = act.AdjustPaneSize({ 'Down', 2 }) },
    { key = 'k', action = act.AdjustPaneSize({ 'Up', 2 }) },
    { key = 'l', action = act.AdjustPaneSize({ 'Right', 4 }) },
    { key = 'LeftArrow',  action = act.AdjustPaneSize({ 'Left', 4 }) },
    { key = 'DownArrow',  action = act.AdjustPaneSize({ 'Down', 2 }) },
    { key = 'UpArrow',    action = act.AdjustPaneSize({ 'Up', 2 }) },
    { key = 'RightArrow', action = act.AdjustPaneSize({ 'Right', 4 }) },
  },
}

-- ═══════════════════════════════════════════════════════════════════════════════
-- GUI STARTUP — single window at home directory
-- ═══════════════════════════════════════════════════════════════════════════════
wezterm.on('gui-startup', function()
  wezterm.GLOBAL.ovav_workspace = 'home'
  wezterm.mux.spawn_window({
    workspace = 'home',
    cwd = wezterm.home_dir,
  })
end)

wezterm.on('format-window-title', function(window)
  local workspace = window:active_workspace()
  return string.format('OVAV %s', workspace)
end)

wezterm.on('format-tab-title', function(tab)
  local title = tab.active_pane.title
  if title and title ~= '' then
    return tab.is_active and string.format(' %s ', title) or string.format(' %s ', title)
  end
  return tab.is_active and ' * ' or ' - '
end)

return config
