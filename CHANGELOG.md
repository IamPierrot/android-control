# Changelog

## 0.1.4 — 2026-12-09

### Added

- A searchable command palette (`Ctrl+P`) and a clickable theme picker (`t`). Choose Catppuccin, Dark, or Light. The app remembers your choice and uses your terminal background by default.
- Mouse navigation for the dashboard, package filters, forms, confirmation dialogs, and setup wizard. Click a pane to focus it, or scroll the pane under the pointer.
- Links between presets, SDK packages, and virtual devices. Inspect a preset’s dependencies, jump from a device to its system image, or create a device from an installed image.

### Changed

- Redesigned the four-pane dashboard with more space for packages, live search, and All, Installed, and Available filters. Smaller terminals show the focused pane.

### Fixed

- SDK refreshes now recheck cached installation status and ignore superseded results.
- Package and device confirmations keep the original target even if a background refresh changes the selection.
