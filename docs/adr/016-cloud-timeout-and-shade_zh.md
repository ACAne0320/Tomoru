# ADR 016：云端慢回应、把失败原因说清、会议面板的底色

[English](016-cloud-timeout-and-shade.md)

Date: 2026-12-26. Status: accepted.

## 背景

2026-12-26 实测 Index-Translate 云端的 35B 模型第一字要 7 到 21 秒（在这台 Mac 上用 curl
量的）。`translate.Cloud()` 8 秒就放弃，所以大多数句子显示「翻译服务没有响应。」。只把超时
放宽，一个 `live.Session` 的 worker 就会被占住那么久：三个 worker 占满以后，慢句后面的
句子都要等。那句提示也说得太笼统：分不清是超时、HTTP 报错还是空回复。另一件不相干的事：
会议模式的底色来自 `meetingShade`，它从不读 `BoxOpacity`，所以那里的底框不透明度滑条没有用。

## 决定

1. `translate.Cloud()` 的 `Timeout` 改为 30 秒（原 8 秒）。`FirstWait` 1.5 秒、`Gap` 2 秒、
   `WarmIdle` 30 秒照旧。
2. 每个提交的句子各自起一个翻译 goroutine，同时在翻几句都可以；固定的 worker 数没了
   （`Config.Parallel`、`Endpoint.Parallel`）。串行的翻译器（`Endpoint.Llama`，本机
   llama-server）还和以前一样，经由队列一次译一句。
3. `subtitle.Failure` 说清原因：HTTP 状态（`translationHTTPStatus`）、回到一半停了
   （`translationStalled`）、空回复（`translationEmpty`）、只有思考内容
   （`translationOnlyThinking`）、超时（`translationTimedOut`）或连不上
   （`translationUnreachable`）；401/402/403/429 和跳过的提示不变。
4. 底框样式下 `meetingShade` 返回 `ui.RGBA(0, 0, 0, BoxOpacity/100)`，并且底框样式不用玻璃
   （`meetingGlass`）：0% 时透过窗口能看到后面的内容。沉浸式保留磨砂玻璃和原来的固定底色。

## 后果

云端的慢回应只让那一句自己晚到，不再拖住后面的句子。句子也不会因为队列满了被跳掉。
字幕的失败提示多了一组文案，五种语言都要译。会议面板也像字幕那样跟随底框不透明度设置。

## 依据

- `app/internal/live/live_test.go`：`TestSlowLineDoesNotHoldNext`。
- `app/internal/ui/subtitle/subtitle_test.go`：`TestFailure`。
- `app/internal/ui/overlay/meeting_test.go`：`TestMeetingBoxOpacity`。
- `app/internal/translate/translate.go`：`Cloud`；`app/internal/live/live.go`：`translateLoop`、
  `translateLine`。
