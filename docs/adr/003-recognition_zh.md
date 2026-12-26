# ADR 003：识别

[English](003-recognition.md)

日期：2026-11-21。状态：采用。

## 背景

这些决策原先写在代码注释里，直到代码不再保留注释。它们涉及各识别适配器（`asr/apple`、`asr/batch`、`asr/llama`、`asr/openai`、`asr/qwencloud`），只记录[识别](../recognition_zh.md)、[本地识别](../local-asr_zh.md)和[引擎协议](../engine-protocol_zh.md)没有写到的部分。

## 决策

1. `still`（`app/internal/asr/apple/apple.go`）：假设 1.3 秒不变即视为停顿，因为说话期间 SpeechTranscriber 的假设大约每秒才变一次；等得更短会在说话中途 finalize。
2. `clausePause`（`apple.go`）：按 0.2 秒的人声停顿 finalize 只用于中文。中文因此保住了词，但英文会丢词（"Today we are …"），日文会把一句问候拆成两半，韩文会在切点处乱字（评测，2026-10-20，`bench/README.md`）。
3. `behind`（`app/internal/asr/batch/batch.go`）：队列里还有至少 1 个输入在等待时，先不推进 `r.decoded` 而把积压音频排到实时边缘，追上后立刻解码，避免白白空等一整轮 `Volatile` 间隔。
4. `Runner.put`（`batch.go`）：输入队列（800 个 512 采样 / 32 ms 的音频切片，约 25 秒音频）满时不等待，而是停掉解码器，runner 以 `ErrBehind` 结束：等待会让引擎的事件和字幕停住，持续整个解码的时间，解码卡死则永远停住。
5. `Runner.Abort`（`batch.go`）取消进行中的解码并停掉解码器，用于关闭的会话。`Stop` 用于暂停的会话，仍会解码最后听到的内容；`finishing`（5 秒）再加 1 秒（`forced`）后转为中止，使卡死的 llama-server 不会让会话永远等下去。`Realtime.Abort`（`app/internal/asr/openai/realtime.go`）放弃正在建立的连接，也不再等最后的文本；Qwen 云端的 `Stop` 一直如此。它们都直接断开 WebSocket，不做关闭握手：对方已不在时，握手最多要等 10 秒。tomoru-asr 直接杀掉（`Process.Kill`）而不是请它退出：它不保存任何东西，而退出要 0.07 秒，解码途中要 0.3 秒。收音的引擎仍是请它退出。llama-server 只在步骤之间停下被取消的请求，所以下一次解码可能要等正在编码的音频（GTX 1650 上 8 秒音频约 0.4 秒）。
6. `Runner.early`（`batch.go`）把提前定稿切在句末标点与下一片之间的中点：一片的时间约在其中间，切在那里会丢掉下一个词的开头。临时结果同时把尚未二次确认的尾字放在内部字段 `Event.Preview`（`StreamDecoder` 带单调长度门禁 `shownRunes` 流式吐字，若解码被长度上限丢弃或为空则撤回预测尾字；`llama.Decoder.DecodeStream` 在读完 `<asr_text>` 发现语种不对时立刻中断重试）。本地解码器（`!caps.Remote`）在开口成段后 `firstDecode`（0.04 秒）即发起首解。说话途中的提前切句（`Sentences(agreed)`）仍严格要求二次确认过的 `agreed` 文本；人声结束后，对不带时间戳且不强加句号的模型，若 `r.last` 至少达到 `minEndedLetters`（6）个实字且带终结标点，停顿封口时间缩到 `endedGap`（0.30 秒）；若 `r.last` 已覆盖人声结束后 `settledTail`（0.15 秒），`finalizeLast` 直接复用该结果跳过纯静音重解。
7. `tokensPerSecond` 和 `tokensMore`（`app/internal/asr/llama/llama.go`）：Qwen3-ASR 每秒音频 12 个 token 再加 16 的上限，是对照真实语音定的：一段英文和中文访谈的 1,400 次解码中，语音每秒 3.6 个 token，第 99 百分位为 7。达到这个长度的回答是模型自说自话，例如在欢呼声上（3 秒欢呼写出 250 次 "Congratulations!"）。Cohere Transcribe（`cohere.go`）沿用这个上限：基准的 29 份参考字幕在它这里每秒 5 个 token，3 秒内最多 15 个。它在上限以内也会打转（"막, " 一遍遍重复），所以一段连续重复 5 次且超过 20 个字时结束解码，只留一遍。
8. `Decoder.ask`（`llama.go`）总是发送 system 消息，没有上下文时为空：没有它，模型更常把噪声当成语音。它还要求 `reasoning_format: none`：2026-11-21 上传的 Qwen3-ASR 文件的 chat template 以 `<asr_text>` 结束推理，llama-server 于是把 `language Japanese` 放进 `reasoning_content`，每个回答都没了语言，因而成了空的。加上这个参数后，新旧文件在四种语言的 20 段上给出相同的文字，指定语言和自动检测都一样。
9. `TestErrors`（`app/internal/asr/openai/openai_test.go`）接受测得为 0 的往返时间：Windows 的时钟精度粗，本地往返可能读成 0。
10. `Realtime.volatile`（`app/internal/asr/openai/realtime.go`）只发送到第一个已提交但文本未到的轮次为止的流式文本。短轮次的文本会晚到一秒，下一轮从 volatile 文本提交的句子曾排到它前面（《只狼》的「狼よ、」出现在它开头的那句之后）。
11. `MaxVocabulary` 和 `weight`（`app/internal/asr/qwencloud/qwencloud.go`）：热词最多 100 个（服务允许 2000 个），权重为其 1 到 5 级中的 4（50 用于至多 50 个词的列表）。
12. `loud`（`qwencloud.go`）：保持连接的"有声"是峰值达到 32768 中的 100，约 -50 dBFS。暂停的视频或没有播放时是数字静音 0，而 -50 dBFS 比任何音乐的安静段落都轻。
13. `Session.run`（`qwencloud.go`）在会话开始时就发起第一次连接，而不是等到第一次人声，让被拒绝的密钥在开始翻译时就显示出来。

## 影响与取舍

跟不上的批量解码器会带着原因结束会话而不是让它冻结，卡死的解码器随 `Stop` 或 `Abort` 结束。在 Apple 识别下，中文比其他语言提交得早。Qwen 云端从每个会话开始就连接并计费，直到第一次因静音挂断。

## 证据

- `app/internal/asr/apple/apple_test.go`：`TestStill`、`TestClausePause`。
- `app/internal/asr/batch/batch_test.go`：`TestBehind`、`TestStopStuck`、`TestAbort`、`TestEarly`、`TestStreamAndEndedGap`。
- `app/internal/asr/llama/llama_test.go`：`TestBound`、`TestDecode`、`TestDecodeStream`。
- `app/internal/asr/openai/realtime_test.go`：`TestRealtimeOrder`、`TestRealtimeAbort`。
- `app/internal/asr/sensevoice/sensevoice_test.go`：`TestStopWhileTheModelLoads`。
- `app/internal/asr/qwencloud/qwencloud_test.go`：`TestIdleSound`、`TestAuth`、`TestStopWaitsForNoAnswer`。
