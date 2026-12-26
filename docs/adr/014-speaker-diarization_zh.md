# ADR 014：字幕标出说话人，并在换人的地方切开语音

[English](014-speaker-diarization.md)

日期：2026-12-02。状态：提议中。

## 背景

字幕不标是谁说的。访谈和播客里，两个人的话常常落在同一段语音里：app 只按人声起止切段（`app/internal/asr/batch`），再按标点和长度断句（`app/internal/segment`）。于是两个人的话变成一句，合成一次翻译：译文去接对方的话，或者把两边并在一起。

这个改动的第一版用 CAM++ 声纹和滚动中心做比较。在三段真实播客上，换人点 ±1 秒内命中：英文 3/19、中文 1/28、日文 0/16 —— 同一人和不同人的余弦区间是重叠的，没有阈值能分开，滚动中心还会被对方的声音带跑。换成 NVIDIA 的 Nemotron 3 Diarization（流式 Sortformer，8 人，openmdw-1.1）后，同样三段是 13/19、25/28、12/16。

## 决定

1. **分离模型用 Nemotron 3 Diarization**，一个 `q8_0` GGUF（107 MB），来自 `nvidia/Nemotron-3-Diarization`，ModelScope 上有 `nv-community/Nemotron-3-Diarization` 镜像。它自己就是流式的、直接给分段，app 里不再做聚类。
2. **跑在 `tomoru-asr` 里**，新增 `diarize` 子命令：`diarize` 命令携带 16 kHz 单声道 PCM，每次换人发一条带起始时刻的 `speaker`，加载成功发 `ready`。音频和切分仍然归 app，和识别一样。
3. **运行库运行时加载，不做链接**。NeMo-Speech.cpp 按后端分发（Metal、CUDA、Vulkan、CPU），链接某一版的程序在缺对应 GPU 库的机器上起不来，会连带把识别一起弄挂。用 `purego` 打开 `nemo_speech_asr_c.{dylib,so}`，Windows 上打开目录里的 `nemo_speech_asr_c*.dll`（v0.4.0 把 ABI 编号写进了文件名，`nemo_speech_asr_c-3.dll`），运行库坏了或没有也只影响分人，原因会进日志和设置里的提示。
4. **运行库是模型条目的一部分**：一次下载拿到 GGUF 和固定 v0.4.0 的 NeMo-Speech.cpp 包，先 GitHub、再 ModelScope 镜像，走设置里的代理。用哪一个包在下载前就按机器定好——macOS arm64 用 Metal，Windows x64 和 Linux x64 有 GPU 用 Vulkan、没有用 CPU 包，Windows arm64 和 Linux arm64 用 CPU 包——因为每个包只链自己的后端。`lib` 里有个 `version` 文件，记着它来自哪个固定版本。固定版本换了，旧版本的运行库就算缺失、不再加载；等 GPU 探测结束（这样才选得对包），app 自己下载新包，每次启动最多一次，模型文件保留。探测失败时，新包和被换掉的运行库是同一种（Vulkan 或 CPU），有 GPU 的机器不会因为一次探测失败就一直留在 CPU 包上；没有旧运行库时用 CPU 包。下好之前不标说话人。解压只留库，放模型旁边的 `lib`；解压完删掉压缩包，删模型时连这个目录一起清。
5. **几何参数 `chunk 9`、`right context 4`**（80 ms 一帧，约 1 秒延迟），说话人缓存、FIFO 和更新周期用模型自己的；运行库有 GPU 就用 GPU，否则用 CPU。
6. **换人就是一次切开**，和以前一样：在换人处收尾当前段、从那里开始新的一段，`preroll` 不跨过切点，`segment` 在下一条 final 结果属于另一个人时以 `speaker` 为由提交。换人要求新声音单独说满 0.4 秒：压着别人说、或者只附和一句都不算，否则一句「嗯」就能把这段切开。灰字带上识别结果给的说话人，提交时不再改名字。Qwen 云端和 OpenAI 实时的结果不带说话人，它们的行取覆盖这一行时间最多的那个声音：行的开始时刻落在换人点之前，取到的是上一个人。
7. **名字是外观，可关**。`prefs.Speakers` 默认关；字幕用 `locales.SpeakerName`，导出加同样的前缀，认不出的声音不标。会话中途分人停了（落后 30 秒，或进程退出），之后的行也不标，原因显示在设置项下面。编号按声音第一次出现的先后，不用模型里的说话人槽位。听到第二个声音之后，才把行当作对话的一方去翻译；提示词里不带编号，换人时不变。
8. **CAM++ 删掉**：模型条目、`embed` 子命令、声纹跟踪器都不留作回退。

## 影响

- 磁盘多 107 MB，加上约 20 MB 运行库。首次加载要几秒（这台 Mac 上约 15 秒，Windows 换 exe 后第一次更久）；下载完就先加载一次，第一次开会话不用等它。加载期间保留最近 15 秒的音频，加载好后补送。
- 换人在一秒内标出，不再是 CAM++ 的两个窗口，而且切开的位置就是换人的位置。
- **同时说话仍然分不开**：一条混音里两人重叠，任何分离都拆不出来，仍是同一行、沿用前一个名字。
- **长会话里两个相近的声音仍可能对调**。FIFO 加长（376 帧，缓存 188，更新周期 144）分得更开，但 CPU 开销是 1.5 倍，2019 年的笔记本 CPU 会跟不上实时；GTX 1650 上用 Vulkan 要 6 倍的 GPU 时间。所以保留模型自己的大小。
- **Apple 识别仍然不参与**：它的音频到不了 app，macOS 上用 Apple 识别时没有名字。
- **Windows arm64 用 CPU 跑**：NVIDIA 在 v0.4.0 给它加了 CPU 包（NVIDIA/NeMo-Speech.cpp#118）。还没有 Windows on Arm 的机器跑过；包里的库都是 arm64，除了 Windows 自带的不依赖别的。Linux x64（Plasma，GTX 1650 上用 Vulkan）和 Windows x64（Vulkan）都在 app 里试过；Windows x64 另外通过 `tomoru-asr diarize` 试过 CPU。

## 依据

- `app/internal/asr/diarize/diarize_test.go`：说话人事件按时间映射成切点，一次轮询里的多个换人各算一次，重复的说话人不算换人，编号按出现先后；加载期间只留最近 15 秒；分人进程退出后，之后的行不带说话人，原因保留下来（`TestEndedDiarizerLeavesNoSpeaker`）。
- `app/internal/models/archive_test.go`：压缩包里只解出库，其余不解；两个镜像按镜像顺序取；删模型时目录一起清。`TestOutdatedRuntimeReplaced`：没有固定版本标记的运行库算缺失、会被换掉；`TestUnknownGPUKeepsTheInstalledBuild`：探测没有结果时包的种类不变；`app/internal/core/speakers_test.go` 的 `TestOutdatedRuntimeDownloadedOnceGPUProbed` 和 `TestOutdatedRuntimeDownloadedOnceGPUProbeFails`。
- `app/internal/segment/segment_test.go`：`TestSpeakerTurn`、`TestSpeakerKeepsSentence`、`TestSpeakerTurnKeepsVolatileOnce`（灰字只提交一次，不是每条结果提交一次）、`TestSpeakerLost`（分人丢了时收尾上一个人的行，不沿用他的编号）。
- `app/internal/asr/batch/speaker_test.go`：换人时收尾当前段并另起一段；第一个人不需要切开也能拿到名字。
- `app/internal/translate/translate_test.go`、`app/internal/history/history_test.go`、`app/internal/ui/subtitle/subtitle_test.go`（胶囊只在提交后画，且要有第二个声音）。
- 这台 Mac 上用 CPU（`chunk 9`、`right 4`）跑 16 秒双人样本：1.21 秒出现说话人 1，9.10 秒换成说话人 2，和模型自己给出的分段一致。上面三段播客的数字来自作者在 PR 里的实测。
- 缓存大小：这台 Mac 上用 Metal 跑接上了分人的本地 `tomoru-bench`（不在仓库里）实时模式，`en-podcast-lex`、`zh-podcast-roundtable`、`ja-podcast-coten` 各 300 秒，模型自己的大小 69% 的行编号正确，FIFO 376、缓存 188、更新周期 144 是 79%。`nemo-speech diarize` 跑 300 秒 `zh-podcast-roundtable`：i5-9300H 的 CPU 上 214 秒对 323 秒，GTX 1650 上用 Vulkan 32 秒对 194 秒。
- 流式取说话人：本地 bench（分人在 Metal 上跑）把同样三段播客各 300 秒送进真实的云端服务。Qwen 云端 278 行，按行开始时刻取 65% 的行对，按覆盖最多取 71%；OpenAI 实时（`gpt-live-transcribe`）250 行，65% 对 77%。
- v0.3.0 对 v0.4.0，都走 `tomoru-asr diarize`：这台 Mac 上用 Metal 跑三段 300 秒播客，换人点 126 个对 125 个，v0.4.0 的每一个都在 v0.3.0 的 0.25 秒内、说话人相同，耗时一样；90 秒 `en-podcast-lex` 在 Linux x64（CPU，以及 GTX 1650 上的 Vulkan）和 Windows x64（CPU，以及 RTX 5060 上的 Vulkan）上都是同样的 13 个换人点。v0.4.0 在 Windows 上第一次用 Vulkan 要编译着色器（13.6 秒，之后 1.6 秒）。
- 帧数变了才读分段：四段播客共 20 分钟用 Metal 跑 `tomoru-asr diarize`，CPU 时间从 5.0 秒降到 2.0 秒，换人点一样，都是 103 个。
