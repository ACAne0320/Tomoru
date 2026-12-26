# ADR 015：麦克风作为一种音源

[English](015-microphone-source.md)

日期：2026-12-26。状态：已采纳。

## 背景

Tomoru 原来只听电脑播放的声音。会议、语音聊天和房间里的说话人就没有字幕：他们的声音到不了 Tomoru 监听的输出，而把它送进虚拟输出设备，大多数人永远配不完。README 里“从不碰麦克风”既是隐私承诺，也是限制。

音源本来就共用一个形状：引擎的 `listen` 选定音源，app 除了 `--app` 和 `--file` 之外不需要知道更多。把麦克风作为同一个菜单里的又一个选项，识别、断句、翻译、记录和统计都不用动。

## 决定

1. 麦克风和全部系统声音、单独一个应用并列，是一种音源（`prefs.MicSource`，ID 是 `mic`；应用的 ID 带点或扩展名，所以不会有应用占用它）。`Prefs.HearsMic`、`HearsApp` 和 `HearsAll` 把三者分开；除了应用，app 会把 `SourceName` 清空，所以应用留下的名字不会显示在麦克风上。
2. 引擎在 `listen` 上接受 `--mic`（`engine/shared` 的 `Platform.Mic`），而且麦克风是**单独**听的：不混系统声音，旁边也不另开音源。`selectSource`（`engine/shared/engine.go`）对 `--mic` 配 `--app` 或 `--file` 直接以 `capture-failed` 拒绝，而不是让 switch 的顺序替它挑一个，所以 `--mic` 到底录什么只由一处决定，不接设备也能测。各平台听自己的默认输入：macOS 用 `AVAudioEngine` 的输入 tap（绝不用 `TapCapture` 那个进程 tap），Windows 用 WASAPI 的默认录音端点（`tc_open_mic`），Linux 用 PulseAudio 的 `@DEFAULT_SOURCE@` 并带 `PA_STREAM_DONT_MOVE`（和监听源一样），这样输入源消失时流就结束，引擎再打开新的默认输入，而不是被服务器搬过去。和跟随默认输出一样，每个平台都跟随默认输入的变化。
3. 麦克风权限和系统录音权限是分开的：新的一对 `microphone-access` 和 `request-microphone-access` 回答它，`no-mic-permission` 是单独的 code，app 能说清缺的是哪个权限，并打开对应的设置页。macOS 用 `AVCaptureDevice.requestAccess` 询问，需要 Info.plist 里的 `NSMicrophoneUsageDescription`（各语言的 `InfoPlist.strings` 也要）；Windows 只读系统的隐私开关，因为关掉时 WASAPI 会拒绝这个端点；Linux 由声音服务器决定。
4. 用户不选麦克风就不录音；选了之后，它和别的声音一样，只发给你选定的识别引擎。app 内、README 和官网的隐私说明都这么写。

## 后果

- 用麦克风的会话和听系统声音的会话不是一回事：会议里说话的人能听到，但会议所在应用的声音听不到；要同时听两者，得开两个 Tomoru，而设置文件并不支持。
- 扬声器放出来的声音被麦克风拾到，在两个音源都选上时会识别两遍，和把自己的输出环回进来一样。
- macOS 的权限在引擎第一次录音时才询问；在那之前 `microphone-access` 回答 `unknown`，app 显示带按钮的提示，而不是让会话无声地失败。
- Linux 上两个命令都回答 `granted`：声音服务器没有按应用分的麦克风权限可问，被拒绝时会以流的 `capture-failed` 表现出来。
- macOS 的输入 tap 在现有的 `feed` 里转换设备的格式，所以它的采样率和声道数不需要特殊处理。

## 证据

- `app/internal/prefs/prefs_test.go`：`TestSource`。
- `app/internal/engine/engine_test.go`：`TestListenArgs`。
- `app/internal/core/core_test.go`：`TestSourceReachesTheSession`。
- `app/internal/ui/panel/panel_test.go`：`TestPanelMicSource`。
