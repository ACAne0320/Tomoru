# ADR 017: Export and import the configuration, and copy a subtitle line's text

[中文](017-export-config-and-copy_zh.md)

Date: 2026-12-26. Status: accepted.

## Context

Settings and scenes take time to tune; an exported file has to come back in. A subtitle line holds
an original and a translation that a user often wants to paste elsewhere; the overlay is not
selectable, and in meeting mode the rows are not either. The hovering overlay has a transparent
drag layer over its whole block, so a button inside the captions would not get the pointer.

## Decision

1. The General settings page gains a "Backup" group with Export config: a Save dialog writes
   `tomoru-config.json`, holding `{"version": 1, "settings": <Prefs>, "scenes": <all scenes>}`
   (`core.ConfigExport`, `Core.ConfigJSON`). API keys stay in the system keychain and are not in
   the file. `Core.ExportConfig` writes it in the background and reports `ConfigExported`, with
   the same Exported toast as a history export.
2. Every original and translation line gets a copy icon button at its tail while the pointer is
   over that line's text; the button stays while the pointer is on it, and is hidden otherwise.
   Its accessible label and tooltip are "Copy original" or "Copy translation"; clicked, it
   writes the text to the clipboard and shows the Copied toast. A line with no text has no
   button; a translation note copies the note.
3. The button is built in a `ui.Overlay` anchored to a same-size spacer in the line's row
   (`AttachTo`, `ui.AnchorTopLeft`), so it is above the hover drag layer. The line's bounds and
   the window pointer decide whether it shows. The line's opacity wraps the whole row.
4. The Backup group also has an Import button: an Open dialog reads a `tomoru-config.json`;
   after a confirmation dialog whose action is Save (`kit.ConfirmKind`), it replaces the settings
   and all scenes (`Core.ImportConfig`). A file of another version or with no languages is
   refused, leaving the current settings as they were.

## Consequences

The configuration can be backed up or moved to another machine by hand. Copying does not change
the line's layout beyond the icon's width; the band grows by the icon it now contains. The button
also shows in the settings preview and guide samples, where clicking it still copies. Import
overwrites the settings and scenes and takes effect at once, including the appearance and
language.

## Evidence

- `app/internal/core/config_test.go`: `TestConfigJSON`, `TestExportConfigWritesAndReports`,
  `TestImportConfig`.
- `app/internal/ui/subtitle/subtitle_test.go`: `TestCopyButtons`, `TestRecordCopyButtons`.
- `app/internal/ui/overlay/overlay_test.go`: `TestCopyFromSubtitles`.
- `app/internal/ui/settings/settings_test.go`: `TestExportConfigRow`.
