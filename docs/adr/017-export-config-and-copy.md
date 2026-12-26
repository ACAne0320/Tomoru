# ADR 017: Export the configuration and copy a subtitle line's text

[中文](017-export-config-and-copy_zh.md)

Date: 2026-12-26. Status: accepted.

## Context

Settings and scenes take time to tune and have no way to leave the machine. A subtitle line holds
an original and a translation that a user often wants to paste elsewhere; the overlay is not
selectable, and in meeting mode the rows are not either. The hovering overlay has a transparent
drag layer over its whole block, so a button inside the captions would not get the pointer.

## Decision

1. The General settings page gains a "Backup" group with Export config: a Save dialog writes
   `tomoru-config.json`, holding `{"version": 1, "settings": <Prefs>, "scenes": <all scenes>}`
   (`core.ConfigExport`, `Core.ConfigJSON`). API keys stay in the system keychain and are not in
   the file. `Core.ExportConfig` writes it in the background and reports `ConfigExported`, with
   the same Exported toast as a history export.
2. Every original and translation line gets a copy icon button at its tail. Its accessible label
   and tooltip are "Copy original" or "Copy translation"; clicked, it writes the text to the
   clipboard and shows the Copied toast. A line with no text has no button; a translation note
   copies the note.
3. The button is built in a `ui.Overlay` anchored to a same-size spacer in the line's row
   (`AttachTo`, `ui.AnchorTopLeft`), so it is above the hover drag layer. The line's opacity
   wraps the whole row.

## Consequences

The configuration can be backed up or moved to another machine by hand. Copying does not change
the line's layout beyond the icon's width; the band grows by the icon it now contains. The button
also shows in the settings preview and guide samples, where clicking it still copies.

## Evidence

- `app/internal/core/config_test.go`: `TestConfigJSON`, `TestExportConfigWritesAndReports`.
- `app/internal/ui/subtitle/subtitle_test.go`: `TestCopyButtons`, `TestRecordCopyButtons`.
- `app/internal/ui/overlay/overlay_test.go`: `TestCopyFromSubtitles`.
- `app/internal/ui/settings/settings_test.go`: `TestExportConfigRow`.
