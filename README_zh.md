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
  <a href="https://github.com/egoist/mygo"><img alt="MyGo 0.9.2" src="https://img.shields.io/badge/MyGo-0.9.2-fbf6ec?labelColor=1f1e4e"></a>
  <a href="https://github.com/bilibili/Index-Translate"><img alt="Translation: Index-Translate" src="https://img.shields.io/badge/translation-Index--Translate-fbf6ec?labelColor=1f1e4e"></a>
  <a href="https://github.com/QwenAudio/SenseVoice"><img alt="Speech recognition: SenseVoice, Qwen-ASR and Apple" src="https://img.shields.io/badge/ASR-SenseVoice_%7C_Qwen--ASR_%7C_Apple-fbf6ec?labelColor=1f1e4e"></a>
</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/tomoru"><img alt="Listed on Awesome MyGo" src="https://awesomemygo.dev/badge.svg"></a>
</p>

<p align="center"><a href="#下载">下载</a> · <a href="README.md">English</a> · <a href="app/CHANGELOG.md">更新记录</a><br>
</p>
<p align="center">基于 <a href="https://github.com/egoist/mygo">MyGo</a> 构建 · 翻译由 <a href="https://github.com/bilibili/Index-Translate">Index-Translate</a> 和 <a href="https://github.com/Tencent-Hunyuan/Hy-MT3">Hy-MT3</a> 提供 · 语音识别由 <a href="https://github.com/QwenAudio/SenseVoice">SenseVoice</a>、<a href="https://github.com/QwenLM/Qwen3-ASR">Qwen-ASR</a> 和 <a href="https://developer.apple.com/documentation/speech/speechanalyzer">Apple</a> 提供</p>

看外语直播、生肉番剧、VTuber 切片、打游戏或开会时，Tomoru 会直接听电脑播放的声音，识别语音并把双语字幕实时显示在屏幕上。

<img alt="Tomoru 给 MyGO!!!!! 的小短片配字幕：楽奈 坐在长椅上吃团子，燈 给她讲月亮上的兔子。她们说的话显示成日文，下面是琥珀色的中文译文，在视频自带的日文字幕上方。" src=".github/assets/zh/demo.webp">

> 视频源来自 [MyGO!!!!!メンバーの日常「十五夜」](https://www.youtube.com/watch?v=aX1HB-XOxQk)，实时双语字幕来自 Tomoru 。

- **看什么都能配字幕**：视频、直播、游戏、会议都能用。可以听系统的全部声音，也可以指定只听某一个应用（比如边打游戏边只听浏览器里的直播）。字幕可以自由拖动（也能拖到另一块屏幕）、缩放、锁定点击穿透，也能在录屏时自动隐藏。
- **本机或云端，自己决定**：语音识别和翻译都可以完全在本机离线运行，也可以使用云端服务。选择本地时，声音和文字不会离开你的电脑；选择云端时，数据只会发送给你所选的云端服务。
- **抢先翻译**：不等对方把整句话说完，先实时显示前半句的大意，说完后再更新为完整译文，看直播不用干等。
- **翻译场景和专名对照表**：语音识别容易把角色或招式听成近音词（比如把「ニンフィア（仙子伊布）」听成「インフィア」、把「メテオ（陨石）」听成「メデオ」），翻译模型也常把名字按字面硬翻（比如把「クラウド（克劳德）」译成「云」）。你可以按常看的番剧、主播或游戏建「场景」词表，不仅保证译名统一，连识别听错的原文字幕也会一起改对；接上你自己的对话 API，还能从字幕记录里学到新名字。
- **顺手翻译屏幕上的文字**：遇到没配音的游戏对话框、视频里的招牌或直播间弹幕，按 `⌥⇧S`（Windows 和 Linux 为 `Alt+Shift+S`）直接框选屏幕，或先截图再按快捷键，就能看到译文。在 macOS、Windows，以及 GNOME、KDE Plasma 或 X11 下的 Linux 上，还可以打开划词翻译：在浏览器、PDF 或游戏 Wiki 里选中文字，点旁边出现的按钮就行。
- 界面支持简体中文、繁体中文、英文、日文和韩文；支持浅色和深色外观。

## 下载

从 [Releases](https://github.com/ACAne0320/Tomoru/releases) 下载最新版本。之后 app 会自动更新。

| 平台 | 要求 |
|---|---|
| macOS | macOS 26 或更新，Apple 芯片 |
| Windows | Windows 11，x64 |
| Linux | x64，Ubuntu 22.04 或同样新的发行版；GNOME 或 KDE 桌面 |

Tomoru 目前没有经过 Apple 公证，Windows 版也没有签名，所以第一次打开要多一步：
- **macOS**：打开 Tomoru。macOS 提示无法验证它时，打开 系统设置 › 隐私与安全性，点 Tomoru 旁边的「仍要打开」。之后 Tomoru 只申请「仅系统录音」权限，用来听播放的声音。
- **Windows**：SmartScreen 警告时，点「更多信息」，再点「仍要运行」。

Linux 上用下面的脚本安装：不需要 root，各发行版都能用，装好后会自动更新。Release 里也有 Debian 包，它不会自动更新。托盘图标要用 `libayatana-appindicator3`，GNOME 上还要有 AppIndicator 扩展（Ubuntu 自带）。GNOME 上首次运行引导还会装上 Tomoru 自己的小 Shell 扩展，让字幕在其他应用上方也能响应指针；装好后要注销并重新登录一次。GNOME 以外的桌面要装 `libgtk-layer-shell0`，字幕才能留在其他窗口之上，Debian 包会自动装上。Linux 上听的是全部系统声音，还不能只听一个应用；在 Wayland 上，框选屏幕前桌面会问一次是否允许截图。

也可以在终端里安装：脚本会下载最新版本，校验无误后安装。在 Mac 上装到「应用程序」，在 Linux 上装到 `~/.local/tomoru.app`。这样装，打开时不用再点「仍要打开」或「仍要运行」。

```sh
# macOS 和 Linux
curl -fsSL https://github.com/ACAne0320/Tomoru/releases/latest/download/install.sh | sh
```

```powershell
# Windows（PowerShell）
irm https://github.com/ACAne0320/Tomoru/releases/latest/download/install.ps1 | iex
```

## 隐私

- Tomoru 听的是电脑播放的声音，不使用麦克风。
- Windows 的「全部系统声音」捕获默认播放设备，并跟随默认输出切换。Teams 等通话在指定应用模式下没有字幕时，改选「全部系统声音」，并把通话的扬声器设为同一设备。
- 声音和文字发到哪里，取决于你选的引擎：本地识别和本地翻译都留在你的电脑上。云端识别发送到对应的云端服务。
- 字幕记录默认关闭。打开后，可以保留听/翻译过的内容，原文和译文只存在你的电脑上，可以随时删除。
- 翻译屏幕上的文字时，只翻译你框选的那一块，图片和译文都不保存。图片只发给你为图片选的引擎：默认是 Index-Translate 云端，也可以选本地模型或你自己的接口。
- 划词翻译默认关闭。打开后，Tomoru 只在本机读取选中的文字来决定是否显示按钮，点了按钮才把它发给你的翻译引擎。它不模拟复制，也不碰剪贴板；密码框里不读取，只有 Linux 上的 Chromium 例外，它像普通选区一样把密码框的文字交给其他 app。GNOME 上需要一个小小的 Shell 扩展，你点击后由 Tomoru 安装；Tomoru 不监听时它什么都不读。

## 制作双语视频

Tomoru 是用来边看边翻译的。如果你要制作双语字幕视频，对字幕质量有要求，可以试试我的另一个项目 [OpenBBQ](https://github.com/ACAne0320/OpenBBQ)：把视频链接或本地文件交给 AI Agent，就能得到可编辑的双语字幕（ASS）和烧录好字幕的成片。它从一位创作者的视频里学到的名字，会沿用到这位创作者之后的视频。发布前你还可以在它的校对界面或 Aegisub 里逐句精修。

## 构建

### macOS

需要 Apple 芯片的 macOS 26、Go 1.27.3 或更新版本，以及 Xcode 26 或它的命令行工具（`xcode-select --install`）。

```sh
scripts/setup.sh              # 引擎、本机识别、人声检测和 llama-server
cd app
go tool mygo dev              # 运行；改代码后自动重新构建并重启
go test ./...                 # 测试
go tool mygo build -sign -    # 打包到 app/build/darwin-arm64/
```

### Windows

需要 Windows 11 x64、Go 1.27.3 或更新版本，以及 [MSYS2](https://www.msys2.org) 和它的 MinGW-w64 编译器（`pacman -S mingw-w64-x86_64-gcc unzip`）。在 MSYS2 的 MINGW64 终端里运行：

```sh
export PATH="$PATH:/c/Program Files/Go/bin"   # MSYS2 默认找不到 Go
scripts/setup.sh                              # 引擎、本机识别、人声检测和 llama-server
cd app
go tool mygo dev                              # 运行；改代码后自动重新构建并重启
go test ./...                                 # 测试
go tool mygo build                            # 打包到 app/build/windows-amd64/
```

### Linux

需要 Linux x64（Ubuntu 22.04 或更新，或同样新的发行版）、Go 1.27.3 或更新版本、C 编译器、pkg-config、libpulse 和 GTK 3 的头文件以及 patchelf。在 Debian 和 Ubuntu 上：

```sh
sudo apt install build-essential pkg-config libpulse-dev libgtk-3-dev patchelf libayatana-appindicator3-1 libgtk-layer-shell0
scripts/setup.sh              # 引擎、本机识别、人声检测和 llama-server
cd app
go tool mygo dev              # 运行；改代码后自动重新构建并重启
go test ./...                 # 测试
go tool mygo build            # 打包到 app/build/linux-amd64/
```

检查和测试见 [开发指南](docs/development_zh.md)，代码在哪里见 [架构](docs/architecture_zh.md)。

想要参与贡献？见 [贡献指南](CONTRIBUTING_zh.md)。安全问题请按 [安全策略](SECURITY_zh.md) 报告。

## 致谢

| 用途 | 项目 | 来自 |
|---|---|---|
| 翻译（免费云端接口 2B / 9B / 35B、本机 2B / 9B 模型） | [Index-Translate](https://github.com/bilibili/Index-Translate) | [哔哩哔哩 Index 团队](https://huggingface.co/IndexTeam) |
| 翻译（本机 1.8B / 7B 模型） | [Hy-MT3](https://github.com/Tencent-Hunyuan/Hy-MT3) | [腾讯混元](https://github.com/Tencent-Hunyuan) |
| 翻译（以前下载过的本机 1.8B / 7B 模型） | [Hy-MT2](https://github.com/Tencent-Hunyuan/Hy-MT2) | [腾讯混元](https://github.com/Tencent-Hunyuan) |
| 语音识别 | [SenseVoice](https://github.com/QwenAudio/SenseVoice) | [阿里千问语音团队](https://github.com/QwenAudio) |
| 语音识别 | [Qwen3-ASR](https://github.com/QwenLM/Qwen3-ASR) | [阿里千问团队](https://github.com/QwenLM) |
| 语音识别（macOS） | [Apple 语音识别](https://developer.apple.com/documentation/speech/speechanalyzer) | [Apple](https://www.apple.com.cn) |
| 界面框架 | [MyGo](https://github.com/egoist/mygo) | [EGOIST](https://github.com/egoist) |
| 运行本机识别模型 | [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) | [k2-fsa](https://github.com/k2-fsa) |
| 运行本机翻译模型和 Qwen3-ASR | [llama.cpp](https://github.com/ggml-org/llama.cpp) | [ggml-org](https://github.com/ggml-org) |
| 人声检测 | [Silero VAD](https://github.com/snakers4/silero-vad)，Core ML 版本由 [FluidInference](https://huggingface.co/FluidInference/silero-vad-coreml) 转换 | [Silero](https://silero.ai) |
| 图标 | [Lucide](https://lucide.dev) | [Lucide 社区](https://github.com/lucide-icons) |

默认的免费云端翻译模型由 Index-Translate 提供，喜欢的话去 [GitHub](https://github.com/bilibili/Index-Translate) 给它点个 Star 吧！

各项目的版本、许可证和声明见[第三方许可证清单](docs/third-party-licenses_zh.md)。

特别感谢：

- [LINUX DO](https://linux.do) 社区对开源项目的支持
- [小众软件](https://www.appinn.com) 对开源项目的支持
- [Awesome MyGo](https://awesomemygo.dev/apps/tomoru) 收录 Tomoru
- [阮一峰科技爱好者周刊（第 420 期）](https://www.ruanyifeng.com/blog/2026/11/weekly-issue-420.html) 介绍 Tomoru

## Tomoru 和 ルビ

<p align="center"><img src=".github/assets/mascot.webp" width="200" alt="Tomoru：靛蓝短发、发尾琥珀色的女孩，开心地抬头看着头顶抱着纸灯笼的企鹅 ルビ"></p>

app 的名字来自看板娘 Tomoru（ともる），一个提着纸灯笼的女孩：灯る 是「点亮」的意思。她头顶的企鹅叫 ルビ（Rubi），名字取自标在难字上方、帮人读懂的那行小字（振假名）。没在翻译时，她们在菜单栏里打瞌睡；开始翻译，就一起醒过来。

> 才、才没有 neta Mygo 中的 [Tomorin](https://zh.wikipedia.org/wiki/%E9%AB%98%E6%9D%BE%E7%87%88) 呢！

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

## 贡献者

<p align="center">
  <a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-0-left.svg" width="22.5%" alt=""></a><a href="https://github.com/elviscai"><img align="top" src="https://tomoru.acane.dev/staff/elviscai.svg" width="11%" alt="elviscai"></a><a href="https://github.com/TARS-snail"><img align="top" src="https://tomoru.acane.dev/staff/tars-snail.svg" width="11%" alt="TARS-snail"></a><a href="https://github.com/GBoxer"><img align="top" src="https://tomoru.acane.dev/staff/gboxer.svg" width="11%" alt="GBoxer"></a><a href="https://github.com/Axianixx"><img align="top" src="https://tomoru.acane.dev/staff/axianixx.svg" width="11%" alt="Axianixx"></a><a href="https://github.com/yihanglee-cn"><img align="top" src="https://tomoru.acane.dev/staff/yihanglee-cn.svg" width="11%" alt="yihanglee-cn"></a><a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-0-right.svg" width="22.5%" alt=""></a><br><a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-1-left.svg" width="22.5%" alt=""></a><a href="https://github.com/7Mrlan"><img align="top" src="https://tomoru.acane.dev/staff/7mrlan.svg" width="11%" alt="7Mrlan"></a><a href="https://github.com/Miser117"><img align="top" src="https://tomoru.acane.dev/staff/miser117.svg" width="11%" alt="Miser117"></a><a href="https://github.com/atiati123"><img align="top" src="https://tomoru.acane.dev/staff/atiati123.svg" width="11%" alt="atiati123"></a><a href="https://github.com/N0rth-W1nd"><img align="top" src="https://tomoru.acane.dev/staff/n0rth-w1nd.svg" width="11%" alt="N0rth-W1nd"></a><a href="https://github.com/Hao4Wang"><img align="top" src="https://tomoru.acane.dev/staff/hao4wang.svg" width="11%" alt="Hao4Wang"></a><a href="https://tomoru.acane.dev/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-1-right.svg" width="22.5%" alt=""></a>
</p>

<p align="center"><a href="https://tomoru.acane.dev/contributors/">看看每个人做了什么</a></p>

## 许可证

代码以 GNU 通用公共许可证 v3.0 或更新版本授权（[LICENSE](LICENSE)）。名称、图标和吉祥物不在此列：见 [商标说明](TRADEMARKS_zh.md)。
