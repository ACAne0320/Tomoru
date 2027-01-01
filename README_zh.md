<p align="center">
  <img src=".github/assets/banner-zh.webp" alt="Tomoru：看什么，都有字幕。Tomoru 和头顶的企鹅 ルビ 抬头看着一句日文和它亮成琥珀色的中文译文。">
</p>

<p align="center">
  <a href="https://github.com/ACAne0320/Tomoru/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/ACAne0320/Tomoru?include_prereleases&amp;label=release&amp;color=f5a524&amp;labelColor=1f1e4e"></a>
  <img alt="macOS, Windows and Linux" src="https://img.shields.io/badge/platform-macOS_%7C_Windows_%7C_Linux-fbf6ec?labelColor=1f1e4e">
  <a href="LICENSE"><img alt="License: GPL-3.0-or-later" src="https://img.shields.io/badge/license-GPL--3.0-fbf6ec?labelColor=1f1e4e"></a>
</p>

<p align="center">
  <a href="app/go.mod"><img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-fbf6ec?logo=go&amp;logoColor=white&amp;labelColor=1f1e4e"></a>
  <a href="https://github.com/egoist/mygo"><img alt="MyGo 0.11.1" src="https://img.shields.io/badge/MyGo-0.11.1-fbf6ec?labelColor=1f1e4e"></a>
  <a href="https://github.com/bilibili/Index-Translate"><img alt="Translation: Index-Translate and Hy-MT" src="https://img.shields.io/badge/translation-Index--Translate_%7C_Hy--MT-fbf6ec?labelColor=1f1e4e"></a>
  <a href="https://github.com/QwenAudio/SenseVoice"><img alt="Speech recognition: SenseVoice, Qwen-ASR, Cohere Transcribe and Apple" src="https://img.shields.io/badge/ASR-SenseVoice_%7C_Qwen--ASR_%7C_Cohere_%7C_Apple-fbf6ec?labelColor=1f1e4e"></a>
</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/tomoru"><img alt="Listed on Awesome MyGo" src="https://awesomemygo.dev/badge.svg"></a>
</p>

<p align="center"><a href="#下载">下载</a> · <a href="https://tomoru.acane.dev">官网</a> · <a href="README.md">English</a> · <a href="app/CHANGELOG.md">更新记录</a></p>

看直播、啃生肉、打游戏还是开会——只要电脑有声音，Tomoru 就在屏幕上亮起实时双语字幕。

<img alt="Tomoru 给一条讲《葬送的芙莉莲》的英文视频配字幕：旁白讲构图规则，每句话显示成英文，下面是浅蓝色的中文译文，话还没说完译文就开始出现。" src=".github/assets/zh/demo.webp">

> 视频：[When Frieren broke a rule to make a better story](https://www.youtube.com/watch?v=0GSZpZGZK44)（pey talks anime）

- **看什么都有字幕**：听整机，或只盯单个应用（边打游戏边听直播）。可拖屏、缩放、点击穿透、录屏隐藏。
- **本机或云端**：识别和翻译均可离线运行，也可走云端——数据只去你选的地方。
- **抢先翻译**：话没说完先出前半句大意，说完补全，看直播不用等。
- **场景词表**：按番剧或游戏建词表，「クラウド」不会翻成「云」，听错的「ニンフィア」也一起改对；接对话 API 还能自动学新词。
- **屏幕与划词**：无配音对话、招牌或弹幕，按 `⌥⇧S`（Win/Linux `Alt+Shift+S`）框选或截屏即翻；支持划词翻译。
- 支持简繁中英日韩、浅色与深色。

开会时打开**会议模式**，原文与译文留在面板里随时回翻。

<img alt="通话窗口旁的会议模式：Tomoru 和 Rubi 用英文商量游戏什么时候发布，面板把每句话和中文译文依次加在前面的内容下面。" src=".github/assets/zh/meeting.webp">

> 合成语音演示，Tomoru 实时识别翻译。

## 下载

| 平台 | 要求 |
|---|---|
| macOS | macOS 26+，Apple 芯片 |
| Windows | Windows 10/11，x64 / arm64 |
| Linux | Ubuntu 22.04+（x64）/ 24.04+（arm64），GNOME 或 KDE |

### 安装包

从 [Releases](https://github.com/ACAne0320/Tomoru/releases) 下载（自动更新）：

- **macOS**：拖入「应用程序」；首次被拦截请前往 隐私与安全性 › **仍要打开**。
- **Windows**：运行安装程序；SmartScreen 点 **更多信息** › **仍要运行**。
- **Linux**：推荐下方终端安装（自动更新）；Releases 另提供 `.deb`（无自动更新）。

### 终端安装

自动校验与安装（免首次打开提示，Linux 支持自动更新）：

```sh
# macOS / Linux
curl -fsSL https://github.com/ACAne0320/Tomoru/releases/latest/download/install.sh | sh
```

```powershell
# Windows（PowerShell）
irm https://github.com/ACAne0320/Tomoru/releases/latest/download/install.ps1 | iex
```

## 隐私

- **不碰麦克风**：只听电脑声音。
- **本地或云端**：本地不出机；云端只发给你选的服务。
- **默认不留记录**：字幕记录默认关闭（开启仅存本地）；屏幕与划词译文不保存。
- **划词默认关闭**：不碰剪贴板，点击翻译才发送。

详见 [隐私说明](docs/privacy_zh.md)。

## 制作双语视频

要做双语字幕视频？试试我的另一个项目 [OpenBBQ](https://github.com/ACAne0320/OpenBBQ)：交给 AI Agent 一个链接或视频，直接出可精修的 ASS 字幕与成片，还能沿用同一创作者的专名。

## 开发

详见 [开发指南](docs/development_zh.md)、[架构说明](docs/architecture_zh.md)、[贡献指南](CONTRIBUTING_zh.md) 与 [安全策略](SECURITY_zh.md)。

## 致谢

| 用途 | 项目 |
|---|---|
| 翻译 | [Index-Translate](https://github.com/bilibili/Index-Translate)、[Hy-MT3](https://github.com/Tencent-Hunyuan/Hy-MT3) |
| 识别 | [SenseVoice](https://github.com/QwenAudio/SenseVoice)、[Qwen3-ASR](https://github.com/QwenLM/Qwen3-ASR)、[Cohere Transcribe](https://huggingface.co/CohereLabs/cohere-transcribe-2.0)、[Apple](https://developer.apple.com/documentation/speech/speechanalyzer) |
| 界面 | [MyGo](https://github.com/egoist/mygo) |
| 推理 | [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx)、[llama.cpp](https://github.com/ggml-org/llama.cpp) |
| 人声 | [Silero VAD](https://github.com/snakers4/silero-vad)（[Core ML](https://huggingface.co/FluidInference/silero-vad-coreml)） |
| 图标 | [Kubai Icons](https://icons.kubai.design)、[Lucide](https://lucide.dev) |
| Live2D | [build-live2d](https://github.com/stvlynn/build-live2d) |

免费云端翻译由 Index-Translate 提供，喜欢就去给它点个 [Star](https://github.com/bilibili/Index-Translate)！完整许可见 [第三方许可证](docs/third-party-licenses_zh.md)。

特别感谢：

- [LINUX DO](https://linux.do) 与 [小众软件](https://www.appinn.com) 对开源的支持
- [Awesome MyGo](https://awesomemygo.dev/apps/tomoru) 收录与 [阮一峰周刊 #420](https://www.ruanyifeng.com/blog/2026/11/weekly-issue-420.html) 推荐

## Tomoru 和 ルビ

<p align="center"><img src=".github/assets/mascot.webp" width="200" alt="Tomoru：靛蓝短发、发尾琥珀色的女孩，开心地抬头看着头顶抱着纸灯笼的企鹅 ルビ"></p>

提着纸灯笼的 **Tomoru**（灯る，「点亮」）与头顶的企鹅 **ルビ**（振假名）。空闲时在菜单栏打瞌睡，开始翻译就一起醒来。

> 才、才没有 neta MyGO!!!!! 的 [Tomorin](https://zh.wikipedia.org/wiki/%E9%AB%98%E6%9D%BE%E7%87%88) 呢！

## 贡献者

<p align="center">
  <a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-0-left.svg" width="0.5%" alt=""></a><a href="https://github.com/elviscai"><img align="top" src="https://tomoru.acane.dev/staff/elviscai.svg" width="11%" alt="elviscai"></a><a href="https://github.com/benisakura"><img align="top" src="https://tomoru.acane.dev/staff/benisakura.svg" width="11%" alt="benisakura"></a><a href="https://github.com/ShirazuNagisa"><img align="top" src="https://tomoru.acane.dev/staff/shirazunagisa.svg" width="11%" alt="ShirazuNagisa"></a><a href="https://github.com/TARS-snail"><img align="top" src="https://tomoru.acane.dev/staff/tars-snail.svg" width="11%" alt="TARS-snail"></a><a href="https://github.com/chocomashimchocomashimaroaro0214-rgb"><img align="top" src="https://tomoru.acane.dev/staff/chocomashimchocomashimaroaro0214-rgb.svg" width="11%" alt="chocomashimchocomashimaroaro0214-rgb"></a><a href="https://github.com/JapanACGlover"><img align="top" src="https://tomoru.acane.dev/staff/japanacglover.svg" width="11%" alt="JapanACGlover"></a><a href="https://github.com/NikoCat233"><img align="top" src="https://tomoru.acane.dev/staff/nikocat233.svg" width="11%" alt="NikoCat233"></a><a href="https://github.com/zhangnjsd"><img align="top" src="https://tomoru.acane.dev/staff/zhangnjsd.svg" width="11%" alt="zhangnjsd"></a><a href="https://github.com/fisk26449-sketch"><img align="top" src="https://tomoru.acane.dev/staff/fisk26449-sketch.svg" width="11%" alt="fisk26449-sketch"></a><a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-0-right.svg" width="0.5%" alt=""></a><br><a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-1-left.svg" width="0.5%" alt=""></a><a href="https://github.com/vanjune"><img align="top" src="https://tomoru.acane.dev/staff/vanjune.svg" width="11%" alt="vanjune"></a><a href="https://github.com/GBoxer"><img align="top" src="https://tomoru.acane.dev/staff/gboxer.svg" width="11%" alt="GBoxer"></a><a href="https://github.com/Axianixx"><img align="top" src="https://tomoru.acane.dev/staff/axianixx.svg" width="11%" alt="Axianixx"></a><a href="https://github.com/yihanglee-cn"><img align="top" src="https://tomoru.acane.dev/staff/yihanglee-cn.svg" width="11%" alt="yihanglee-cn"></a><a href="https://github.com/7Mrlan"><img align="top" src="https://tomoru.acane.dev/staff/7mrlan.svg" width="11%" alt="7Mrlan"></a><a href="https://github.com/Miser117"><img align="top" src="https://tomoru.acane.dev/staff/miser117.svg" width="11%" alt="Miser117"></a><a href="https://github.com/atiati123"><img align="top" src="https://tomoru.acane.dev/staff/atiati123.svg" width="11%" alt="atiati123"></a><a href="https://github.com/N0rth-W1nd"><img align="top" src="https://tomoru.acane.dev/staff/n0rth-w1nd.svg" width="11%" alt="N0rth-W1nd"></a><a href="https://github.com/Hao4Wang"><img align="top" src="https://tomoru.acane.dev/staff/hao4wang.svg" width="11%" alt="Hao4Wang"></a><a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-1-right.svg" width="0.5%" alt=""></a>
</p>

<p align="center"><a href="https://tomoru.acane.dev/contributors/">看看每个人做了什么</a></p>

## Star 历史

<p align="center">
  <a href="https://www.star-history.com/#ACAne0320/Tomoru&amp;Date">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=ACAne0320/Tomoru&amp;type=date&amp;theme=dark">
      <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=ACAne0320/Tomoru&amp;type=date">
      <img alt="ACAne0320/Tomoru 的 GitHub Star 随时间变化" src="https://api.star-history.com/svg?repos=ACAne0320/Tomoru&amp;type=date">
    </picture>
  </a>
</p>

## 许可证

代码采用 [GPL-3.0-or-later](LICENSE)；名称、图标与吉祥物见 [商标说明](TRADEMARKS_zh.md)。
