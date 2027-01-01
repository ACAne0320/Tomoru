<p align="center">
  <img src=".github/assets/banner-en.webp" alt="Tomoru: subtitles for anything you watch. Tomoru, with her penguin Rubi on her head, looks up at a Japanese line and its English translation, lit in amber.">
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

<p align="center"><a href="#download">Download</a> · <a href="https://tomoru.acane.dev/en/">Website</a> · <a href="README_zh.md">中文</a> · <a href="app/CHANGELOG.md">Changelog</a></p>

Live streams, raw anime, games, or meetings—if your computer plays it, Tomoru lights up your screen with live bilingual subtitles.

<img alt="Tomoru over an English video essay on Frieren: as the narrator talks about the rules of composition, each sentence shows in English over its Japanese translation in light blue, and the translation starts before the sentence ends." src=".github/assets/en/demo.webp">

> Video: [When Frieren broke a rule to make a better story](https://www.youtube.com/watch?v=0GSZpZGZK44) by pey talks anime

- **Subtitles for anything**: All system audio or one app (a browser stream while you game). Drag across screens, click through, hidden from recordings.
- **Local or cloud**: Run offline or in the cloud—data goes only where you choose.
- **Translate ahead**: See the gist mid-sentence before the full line lands.
- **Scenes & glossaries**: Per-anime or game wordlists keep *Cloud* from becoming "cloud" and fix misheard names like *Sylveon*. Bring a chat API to learn new ones.
- **Screen & selection**: Press `⌥⇧S` (`Alt+Shift+S` on Win/Linux) for unvoiced dialogue, signs, or chat; opt-in selection translation too.
- English, Chinese, Japanese & Korean; light and dark.

In a call, **meeting mode** keeps a scrollable bilingual transcript.

<img alt="Meeting mode beside a call: Tomoru and Rubi plan a game's release in Japanese, and the panel adds each sentence with its English translation under the earlier ones." src=".github/assets/en/meeting.webp">

> Staged with synthetic voices; live by Tomoru.

## Download

| Platform | Requirements |
|---|---|
| macOS | macOS 26+, Apple silicon |
| Windows | Windows 10/11, x64 / arm64 |
| Linux | Ubuntu 22.04+ (x64) / 24.04+ (arm64), GNOME or KDE |

### Install from Releases

Grab from [Releases](https://github.com/ACAne0320/Tomoru/releases) (auto-updates):

- **macOS**: Drag to Applications; if blocked, allow in Privacy & Security › **Open Anyway**.
- **Windows**: Run setup; on SmartScreen, click **More info** › **Run anyway**.
- **Linux**: Use the terminal command below (auto-updates); `.deb` in Releases does not.

### Install from terminal

Verified install (no first-launch warnings; auto-updates on Linux):

```sh
# macOS / Linux
curl -fsSL https://github.com/ACAne0320/Tomoru/releases/latest/download/install.sh | sh
```

```powershell
# Windows (PowerShell)
irm https://github.com/ACAne0320/Tomoru/releases/latest/download/install.ps1 | iex
```

## Privacy

- **No microphone**: System audio only.
- **Local or cloud**: Local stays on-device; cloud talks only to your chosen service.
- **Nothing saved by default**: History is off by default (local when on); screen and selection translations are never saved.
- **Opt-in selection**: Off by default, never touches clipboard, translates only on click.

See [docs/privacy.md](docs/privacy.md).

## Making bilingual videos

Making bilingual videos? Try my other project, [OpenBBQ](https://github.com/ACAne0320/OpenBBQ)—give an AI agent a link or file for editable ASS subtitles and a burned-in video, keeping names across a creator's uploads.

## Development

See [development](docs/development.md), [architecture](docs/architecture.md), [CONTRIBUTING](CONTRIBUTING.md), and [SECURITY](SECURITY.md).

## Credits

| For | Project |
|---|---|
| Translation | [Index-Translate](https://github.com/bilibili/Index-Translate), [Hy-MT3](https://github.com/Tencent-Hunyuan/Hy-MT3) |
| Speech | [SenseVoice](https://github.com/QwenAudio/SenseVoice), [Qwen3-ASR](https://github.com/QwenLM/Qwen3-ASR), [Cohere Transcribe](https://huggingface.co/CohereLabs/cohere-transcribe-2.0), [Apple](https://developer.apple.com/documentation/speech/speechanalyzer) |
| UI | [MyGo](https://github.com/egoist/mygo) |
| Runtime | [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx), [llama.cpp](https://github.com/ggml-org/llama.cpp) |
| VAD | [Silero VAD](https://github.com/snakers4/silero-vad) ([Core ML](https://huggingface.co/FluidInference/silero-vad-coreml)) |
| Icons | [Kubai Icons](https://icons.kubai.design), [Lucide](https://lucide.dev) |
| Live2D | [build-live2d](https://github.com/stvlynn/build-live2d) |

Free cloud translation is powered by Index-Translate—give it a [star](https://github.com/bilibili/Index-Translate)! Notices in [third-party licenses](docs/third-party-licenses.md).

Special thanks:

- [LINUX DO](https://linux.do) & [Appinn](https://www.appinn.com) for supporting open source
- [Awesome MyGo](https://awesomemygo.dev/apps/tomoru) & [Ruanyifeng Weekly #420](https://www.ruanyifeng.com/blog/2026/11/weekly-issue-420.html) for featuring Tomoru

## Tomoru and Rubi

<p align="center"><img src=".github/assets/mascot.webp" width="200" alt="Tomoru, a girl with an indigo bob and amber tips, looks up happily at Rubi, a penguin holding a paper lantern on her head"></p>

**Tomoru** (灯る, "to light up"), carrying a paper lantern, and **Rubi** (ルビ, furigana) on her head. They doze in your menu bar until subtitles start.

> I-it's not a nod to MyGO!!!!!'s [Tomorin](https://en.wikipedia.org/wiki/Tomori_Takamatsu) or anything!

## Contributors

<p align="center">
  <a href="https://tomoru.acane.dev/en/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-0-left.svg" width="0.5%" alt=""></a><a href="https://github.com/elviscai"><img align="top" src="https://tomoru.acane.dev/staff/elviscai.svg" width="11%" alt="elviscai"></a><a href="https://github.com/benisakura"><img align="top" src="https://tomoru.acane.dev/staff/benisakura.svg" width="11%" alt="benisakura"></a><a href="https://github.com/ShirazuNagisa"><img align="top" src="https://tomoru.acane.dev/staff/shirazunagisa.svg" width="11%" alt="ShirazuNagisa"></a><a href="https://github.com/TARS-snail"><img align="top" src="https://tomoru.acane.dev/staff/tars-snail.svg" width="11%" alt="TARS-snail"></a><a href="https://github.com/chocomashimchocomashimaroaro0214-rgb"><img align="top" src="https://tomoru.acane.dev/staff/chocomashimchocomashimaroaro0214-rgb.svg" width="11%" alt="chocomashimchocomashimaroaro0214-rgb"></a><a href="https://github.com/JapanACGlover"><img align="top" src="https://tomoru.acane.dev/staff/japanacglover.svg" width="11%" alt="JapanACGlover"></a><a href="https://github.com/NikoCat233"><img align="top" src="https://tomoru.acane.dev/staff/nikocat233.svg" width="11%" alt="NikoCat233"></a><a href="https://github.com/zhangnjsd"><img align="top" src="https://tomoru.acane.dev/staff/zhangnjsd.svg" width="11%" alt="zhangnjsd"></a><a href="https://github.com/fisk26449-sketch"><img align="top" src="https://tomoru.acane.dev/staff/fisk26449-sketch.svg" width="11%" alt="fisk26449-sketch"></a><a href="https://tomoru.acane.dev/en/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-0-right.svg" width="0.5%" alt=""></a><br><a href="https://tomoru.acane.dev/en/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-1-left.svg" width="0.5%" alt=""></a><a href="https://github.com/vanjune"><img align="top" src="https://tomoru.acane.dev/staff/vanjune.svg" width="11%" alt="vanjune"></a><a href="https://github.com/GBoxer"><img align="top" src="https://tomoru.acane.dev/staff/gboxer.svg" width="11%" alt="GBoxer"></a><a href="https://github.com/Axianixx"><img align="top" src="https://tomoru.acane.dev/staff/axianixx.svg" width="11%" alt="Axianixx"></a><a href="https://github.com/yihanglee-cn"><img align="top" src="https://tomoru.acane.dev/staff/yihanglee-cn.svg" width="11%" alt="yihanglee-cn"></a><a href="https://github.com/7Mrlan"><img align="top" src="https://tomoru.acane.dev/staff/7mrlan.svg" width="11%" alt="7Mrlan"></a><a href="https://github.com/Miser117"><img align="top" src="https://tomoru.acane.dev/staff/miser117.svg" width="11%" alt="Miser117"></a><a href="https://github.com/atiati123"><img align="top" src="https://tomoru.acane.dev/staff/atiati123.svg" width="11%" alt="atiati123"></a><a href="https://github.com/N0rth-W1nd"><img align="top" src="https://tomoru.acane.dev/staff/n0rth-w1nd.svg" width="11%" alt="N0rth-W1nd"></a><a href="https://github.com/Hao4Wang"><img align="top" src="https://tomoru.acane.dev/staff/hao4wang.svg" width="11%" alt="Hao4Wang"></a><a href="https://tomoru.acane.dev/en/contributors/"><img align="top" src="https://tomoru.acane.dev/staff/row-1-right.svg" width="0.5%" alt=""></a>
</p>

<p align="center"><a href="https://tomoru.acane.dev/en/contributors/">See what each of them did</a></p>

## Star history

<p align="center">
  <a href="https://www.star-history.com/#ACAne0320/Tomoru&amp;Date">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=ACAne0320/Tomoru&amp;type=date&amp;theme=dark">
      <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=ACAne0320/Tomoru&amp;type=date">
      <img alt="GitHub stars of ACAne0320/Tomoru over time" src="https://api.star-history.com/svg?repos=ACAne0320/Tomoru&amp;type=date">
    </picture>
  </a>
</p>

## License

Code under [GPL-3.0-or-later](LICENSE); name, icons, and mascot under [TRADEMARKS](TRADEMARKS.md).
