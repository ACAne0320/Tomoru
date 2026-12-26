# ADR 017：导出和导入配置，给原文和译文加复制按钮

[English](017-export-config-and-copy.md)

Date: 2026-12-26. Status: accepted.

## 背景

设置和翻译场景要花时间调；导出的文件也得能读回来。字幕的一行有原文和译文，用户常想把它贴到别处；
悬浮字幕不能选中文字，会议模式的行也一样。悬停时的悬浮字幕有一层透明的拖动层盖住整块，放在字幕
里面的按钮拿不到指针。

## 决定

1. 偏好设置页新增「配置备份」一组，其中的「导出配置」打开保存对话框，写出 `tomoru-config.json`：
   `{"version": 1, "settings": <Prefs>, "scenes": <全部场景>}`（`core.ConfigExport`、
   `Core.ConfigJSON`）。API 密钥留在系统钥匙串里，不在这个文件里。`Core.ExportConfig` 在后台
   写文件并报告 `ConfigExported`，和字幕记录导出一样显示「已导出」。
2. 每一条原文和译文在末尾有一个复制图标按钮，只在指针停在该行文字上时显示；指针移到按钮上
   时按钮还在，其余时候隐藏。它的无障碍名称和提示是「复制原文」或「复制译文」；点击把文字
   写入剪贴板，并显示「已复制」。没有文字的行没有按钮；译文提示复制的是提示文字。
3. 按钮建在 `ui.Overlay` 里，用 `AttachTo`、`ui.AnchorTopLeft` 挂到行内同尺寸的占位块上，
   因而在悬停的拖动层之上。行的边界和窗口指针决定它是否显示。行自己的不透明度包住整行。
4. 「配置备份」里还有「导入」：打开对话框读取 `tomoru-config.json`，在按钮为「保存」的
   确认对话框（`kit.ConfirmKind`）后替换设置和全部场景（`Core.ImportConfig`）。版本不对
   或没有语言的文件会被拒绝，当前设置保持原样。

## 后果

配置可以手动备份或搬到另一台机器。复制不会改变行的排版，只是底框随图标变宽。设置预览和引导示例
里也有这个按钮，点击同样可以复制。导入会覆盖设置与场景并立即生效，包括外观和界面语言。

## 证据

- `app/internal/core/config_test.go`：`TestConfigJSON`、`TestExportConfigWritesAndReports`、
  `TestImportConfig`。
- `app/internal/ui/subtitle/subtitle_test.go`：`TestCopyButtons`、`TestRecordCopyButtons`。
- `app/internal/ui/overlay/overlay_test.go`：`TestCopyFromSubtitles`。
- `app/internal/ui/settings/settings_test.go`：`TestExportConfigRow`。
