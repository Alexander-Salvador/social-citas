# OVAV — Fish Syntax Colors (dark theme optimized for WezTerm)
# Canonical source: config/fish/41-ovav-syntax-colors.fish
# Deploy target: ~/.config/fish/conf.d/41-ovav-syntax-colors.fish
# Purpose: Consistent dark-theme syntax highlighting across all OVAV fish sessions.

set -g fish_color_normal c0caf5
set -g fish_color_command 00ff9c --bold
set -g fish_color_keyword b86bff --bold
set -g fish_color_quote 7dcfff
set -g fish_color_redirection b86bff
set -g fish_color_end b86bff
set -g fish_color_error ff4d7d --bold
set -g fish_color_param c0caf5
set -g fish_color_option ffbf3f --bold
set -g fish_color_comment 5f6b93 --italics
set -g fish_color_selection c0caf5 --background=283457
set -g fish_color_search_match ffbf3f --background=283457
set -g fish_color_operator b86bff
set -g fish_color_escape ff4d7d
set -g fish_color_autosuggestion 5f6b93
set -g fish_color_cancel ff4d7d
set -g fish_color_valid_path 00d5ff --underline
set -g fish_color_history_current ffbf3f --bold
set -g fish_color_status ff4d7d
set -g fish_color_cwd 7dcfff
set -g fish_color_cwd_root ff4d7d
set -g fish_color_user 00d5ff
set -g fish_color_host 7dcfff
set -g fish_color_host_remote ff4d7d
