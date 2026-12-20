# Changelog

All notable changes to `ez-ssh` will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.2] - 2026-12-20

### Changed
- Restore full-height sidebar winter/snowman widget down to the bottom of the screen.
- Remove `Detected in ~/.ssh/config` rows and hints from empty Hosts view, Quick Terminal modal, and New SSH Host modal (Quick Terminal and `Import ~/.ssh/config` remain available; typing an alias still connects silently on `Enter`).
- Unify all borders, panel dividers, and unfocused input borders to crisp `Surface1` contrast for clean continuous lines across all views and modals.
- Use atomic replacement (`mv -f`) in `scripts/install-release.sh` so upgrading while `ez-ssh` is running never hits `Text file busy`.

## [1.1.1] - 2026-12-20

### Fixed
- Fix `New SSH Host` modal right border alignment caused by ambiguous-width `◀`/`▶` and Nerd Font icon inside the `OS Icon` selector (now uses strict 1-cell `‹`/`›` and crisp colorized label).
- Improve modal divider contrast (`Surface1`), brighten `Catppuccin Mocha` border tokens so rounded lines stay crisp and readable, and add balanced breathing room between `Cancel` / `Save Host` buttons and navigation hints.
- Redesign `Ctrl+R` password visibility toggle into clean right-aligned bracket-free `Ctrl+R · Show` / `Ctrl+R · Hide` styling across Host modal, Keychain modal/inspector, Host Details, and Auth Failed card.
- Wrap Host Details empty message cleanly without awkward truncation and cap sidebar winter widget height on tall windows.

### Added
- Seamless `~/.ssh/config` one-call alias support: connect directly by typing an alias (e.g. `server`) in Search bar or Quick Terminal (`t`), click detected alias rows in empty Hosts view, or auto-fill `New SSH Host` modal via `Tab` / `Ctrl+O`.

## [1.1.0] - 2026-12-20

### Added
- Dynamic Termius-inspired theme system with 9 curated dark & light palettes (`Catppuccin Mocha`, `Catppuccin Latte`, `Tokyo Night`, `Nord Frost`, `One Dark Pro`, `Dracula Soft`, `Gruvbox Warm`, `Everforest`, `Solarized Light`), live preview picker (`Alt+T`, `T`, or top-bar `Theme` pill), terminal OSC 4/10/11 palette syncing, and JSON persistence.
- Password visibility toggle (`Ctrl+R` show/hide) in Host modal, Keychain modal, Generate Key modal, and Auth Failed card, plus password reveal (`p` or click) in Host Details and Keychain Inspector.
- Full scrollback-aware stream text selection with mouse-wheel scrolling and edge auto-scroll during drag, plus `Alt+A` to copy entire session history.
- Ultra-light build & release optimization (`-trimpath`, `-ldflags="-s -w -buildid="`, `debug.SetGCPercent(60)`, UPX LZMA compression for Linux binaries, and `Makefile` with `build-tiny`).

### Fixed
- Forward DECSET mouse events (`?1000`/`?1002`/`?1003`/`?1006` SGR & legacy X10) to nested TUI apps (`opencode`, `agy`, `vim`, `htop`, `tmux`) instead of hijacking clicks as copy; hold `Shift` + drag for local selection.
- Ignore spurious clicks on terminal breathing-room gap rows and translate wheel scroll to arrow keys in alt-screen apps without mouse reporting.
- Responsive adaptive sidebar width, Host Details breakpoint, SFTP toolbar compaction, and Host card hitbox alignment (`curY`).

## [1.0.1] - 2026-11-26

### Fixed
- Classify `SSH_MSG_USERAUTH_FAILURE` (`unexpected message type 51`) properly as an authentication failure during SSH login.
- Harden APT repository release signing in GitHub Actions (avoid `Release` self-hashing, enforce loopback pinentry / `--passphrase-file`, verify signatures with `gpgv`, and support manual `workflow_dispatch` APT sync).

## [1.0.0] - 2026-11-26

### Added
- Local, zero-cloud SSH & SFTP Manager TUI built in Go with Bubble Tea, Lip Gloss, `charmbracelet/x/vt`, `pkg/sftp`, and pure-Go SQLite.
- Global top workspace tab bar with Vaults (`Alt+1`), Dual-Pane SFTP (`Alt+2`), and embedded SSH session tabs (`Alt+3`–`Alt+9`).
- Hosts grid with OS Nerd Font icons, `~/.ssh/config` auto-import (`I`), quick terminal (`t`), and structured host detail inspector (`i`).
- AES-256-GCM encrypted Keychain (`2`) with Ed25519 / RSA-4096 keypair generation (`g`), clipboard public-key copy (`c`), and `ssh-copy-id` (`s`).
- Background Local (`-L`), Remote (`-R`), and Dynamic SOCKS5 (`-D`) Port Forwarding (`3`).
- Multi-line Snippets CRUD and remote SSH execution (`4`), `~/.ssh/known_hosts` viewer/cleaner (`5`), and connection audit Logs with sanitized transcript viewer (`6`).
- Cross-distro packaging (`deb`, `rpm`, `apk`, Arch Linux, `.tar.gz`), GitHub Releases pipeline, and signed APT repository automation.
