# ADR 002：实时会话与分句

[English](002-live-session-and-segmenting.md)

日期：2026-11-21。状态：采用。

## 背景

这些决策原先写在代码注释里，直到代码不再保留注释。它们涉及 Tomoru 认识的语言（`lang`）、识别文本如何成句（`segment`），以及实时会话如何生成草稿译文（`live`），只记录[识别](../recognition_zh.md)和[场景](../scenes_zh.md)尚未写明的部分。

## 决策

1. `lang.All`（`app/internal/lang/lang.go`）是 Qwen ASR 能识别的 30 种语言（涵盖系统识别和 SenseVoice 的语言），加上只用于书写的繁体中文（`zh-Hant`）。同一份列表既是翻译目标语言，也是识别所听的语言；`zh` 指普通话，以简体中文书写。
2. `clean`（`app/internal/segment/segment.go`）统一识别结果的空格：Apple 的 SpeechAnalyzer 在中文和日文里写出 " ，"，并在英文单词前加空格。
3. `alignEnd`（`segment.go`）用字母和数字上的编辑距离（忽略大小写）找出已提交文本在修订后假设中的位置，从不按字符串偏移：识别器会原地改写先前的文本，包括标点和字。
4. `firstSentenceEnd` 和 `periodEnds`（`app/internal/segment/sentence.go`）："。！？" 等总是结束句子；句点在以下情况不结束：小数点或词内（"3.5"、"e.g."）、缩写或首字母（"Mr."、"J."）、后接小写词（"etc. and"），与 ICU 带英文例外的断句一致。规则偏向不断句：漏掉句末只让一段推迟到下一个停顿，误断则拆开一句，翻译更差。
5. `maybeDraft`（`app/internal/live/live.go`）在以空格分词的语言（`lang.Spaced`）中去掉待定文本的最后一个词，除非其后已有空格：它可能只听到一半（"tips" 听成 "ti"），模型会去猜剩下的部分。草稿流式上屏期间会抑制更短的中间增量，避免刷新中途把已显示的文字缩回，流失败时回退到上次成功完成的草稿；使用本地 `llama-server`（`Serial`）时草稿采用更宽松的触发节奏（`serialDraftEvery` 与更大字数步长），且已有正式行在翻译时主动让路，避免和本地识别或正式翻译争抢 GPU。
6. 已提交的行在流式译文长度追上 `Line.Draft` 之前（`utf8.RuneCountInString(l.Tgt) < utf8.RuneCountInString(l.Draft)`）继续显示草稿（`app/internal/ui/subtitle/subtitle.go`），长度追平或 `Done` 后立刻切到流式译文：行不会缩短，同时后半句译文不必等整句完成就能提前流式上屏。只有正在听的那一行从空白流式出现；已提交的行滚出视野后再回来（比如听到的片段被撤回），直接显示已有文字，只流式显示新增部分。
7. 暂停（`Session.Finish`，`app/internal/live/lifecycle.go`）立刻停止收音，把正在听的那句提交（`Segmenter.Flush`），并让已提交的每一行译完再关闭会话。以前直接取消，暂停前说的最后一句就丢了（#253）。提交的内容包括屏幕上识别器还没确认的字（`confirmPreview`），以前这些字会丢（#288）。它不等识别器自己的最后结果：那样或许能改对一个字，但最多要等 5 秒，识别器卡死时则永远等不到。等待时间由翻译接口自己的超时限定。Tomoru 立刻显示已暂停；历史记录、这一段的用量和释放本地模型等会话关闭后再做（`SessionController.ended`），在那之前它的模型仍算在用（`Core.heldEngines`）。这期间再次开始会显示"正在准备收听…"并等它译完（`SessionController.wait`）：关闭它会取消那一行（#260），而两个会话同时运行会共用一份历史记录、一段用量和模型。等了 3 秒还没译完就关闭它，免得为了一行漏听更多的话；本地模型保持加载，留给新会话。退出会立刻关闭它，取消还没译完的（`SessionController.endNow`）。
8. 关闭会话（`Session.Close`：更换语言、引擎、声音来源或场景，会话出错结束，退出应用）还会中止识别器（`Recognizer.Abort`），`Finish` 还在等待时也一样。这时识别器发来的内容会话都会丢弃，界面线程却曾等它识别完最后一句：Qwen3-ASR 0.6 秒，连接已断时最长 8 秒（#282）。它仍会等识别器和引擎结束，所以两个会话不会重叠。暂停仍用 `Stop`，让它们自己结束，不在界面线程上等。
9. `FinalsCorrect`（`segment.Config`、`live.Config`）：有的识别服务定稿比临时结果好得多（Qwen-Audio-4），从临时结果提交的句子要等这段话的定稿到了才算落定。`Segmenter.correct` 给每句找出它在定稿里的那一段：`alignEnds` 把整段话一次对齐（逐句对齐时，遇到临时结果漏掉的话就会错位），`boundary` 再把边界挪到 8 个字母以内的句末或词首。会话（`app/internal/live/correct.go`）立刻显示这一行和它的译文，但落定后才算完成，因为历史记录在一行完成时只写一次。用词变了、或变成问句的行会重新翻译，排在新句子后面（`nextQueued`），新译文出来前显示旧译文，失败就保留旧译文。暂停、关闭，或定稿里没有文字时，按原样落定。因静音挂断时（`engine.EventHungUp`）也是，并先把还没提交的字提交，因为不会再有它们的定稿。

## 影响与取舍

英文等以空格分词的语言，草稿比说话者落后一个词。句点规则会漏掉一些真正的句末，这些句子要等停顿或两行切分。已提交行的正式译文在流式长度追平草稿后即刻无缝接管，不再等到整句结束。

## 证据

- `app/internal/segment/correct_test.go`：`TestFinalsCorrect`、`TestBoundary`。
- `app/internal/live/correct_test.go`：`TestCorrectionsCompleteEveryLineOnce`、`TestNewSentencesGoBeforeCorrections`。
- `app/internal/segment/segment_test.go`：`TestClean`、`TestAlignEnd`、`TestFirstSentenceEnd`、`TestFlush`。
- `app/internal/live/lifecycle_test.go`：`TestFinishKeepsSentenceInProgress`、`TestFinishKeepsUnconfirmedText`、`TestFinishWithNothingLeftStopsAtOnce`、`TestStopDuringFinishCancels`、`TestCloseAbortsTheRecognizer`、`TestFinishDrainsTheRecognizer`。
- `app/internal/core/pause_test.go`：`TestPauseLetsTheLastSentenceFinish`、`TestFinishingSessionKeepsItsModel`、`TestStartWhileFinishingWaitsForTheLastSentence`、`TestStartGivesUpOnASlowLastSentence`、`TestPauseWhileWaitingKeepsPaused`。
- `app/internal/live/live_test.go`：`TestDraftStreamAndPreview`、`TestSerialYieldsDrafts`。
- `app/internal/ui/subtitle/subtitle_test.go`：`TestVisible`（较短的流式译文期间保留草稿）、`TestStreamingTakesOverDraft`、`TestTextStreamRevealWave`、`TestCommittedLineKeepsTextWhenScrolledBack`。
