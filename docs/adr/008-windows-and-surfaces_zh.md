# ADR 008：窗口与界面

[English](008-windows-and-surfaces.md)

日期：2026-11-21。状态：采用。

## 背景

这些决定原本写在代码注释里，代码不再带注释后移到这里。范围是桌面入口（`app/main.go`、`app/osversion_*.go`）和各个界面：`ui/shell`、`ui/settings`、`ui/guide`、`ui/overlay`、`ui/subtitle`、`ui/imagecard`、`ui/panel` 和 `ui/shared`。[架构](../architecture_zh.md)、[设计语言](../design-system_zh.md)、[场景](../scenes_zh.md)和[图片翻译](../image-translation_zh.md)已经写明的不再重复。

## 决策

### 应用与 shell

1. `main`（`app/main.go`）在首次引导完成前，一启动就用普通应用的激活策略，而不是之后再切换。到了前台才切换的话，macOS 不把它放进可切回的应用里，权限提示回答后还会把前台交给之前的应用，常常是系统设置。引导在 `Asking` 或 `ScreenAsking` 结束后仍会用 `nav.Focus()` 把前台拿回来（`guide/permission.go`、`guide/picture.go`）。
2. 再次启动应用时，`main` 打开设置（`OnSecondInstance`，以及 `OnActivate`：macOS 不启动第二个实例，而是请正在运行的那个重新打开），因为菜单栏图标可能藏在刘海后面。
3. `main` 把 llama-server 的日志写进单独的文件，不混进 `tomoru.log`，因为它输出很多。
4. `osVersion`（`app/osversion_windows.go`）从 build 22000 起把系统称为 Windows 11，因为 Windows 11 报告的版本仍是 10.0。
5. 系统在登录时打开应用时（`WasOpenedAtLogin`），`Launch`（`shell/shell.go`）不管设置怎么写都不开始翻译：用户还没要字幕。
6. `openTrayMenu`（`shell/tray.go`）只在右键弹出时给托盘图标设菜单，弹完就去掉，因为带菜单的托盘图标左键也会打开菜单，而左键要打开面板。
7. `OpenPanel`（`shell/nav.go`）也能从字幕层里的按钮打开面板，字幕层还用提示显示翻译的状态（`notice`，`overlay/overlay.go`），因为用户看着字幕，菜单栏图标可能看不见：macOS 会把状态栏图标藏到刘海后面，采集时还会多出一个录制指示器占地方。
8. `ShowSettingsPage`（`shell/nav.go`）在 Linux 上用 `SetGTKCSS` 把设置窗口的标题栏按钮调成浅色。GTK 按主题颜色画它们，浅色主题里是深色，不管窗口本身是什么，而这里它们在夜色上。
9. `ShowGuide`（`shell/nav.go`）在 Windows 上隐藏系统标题栏（它是白的），引导在纸面上、窗口控制按钮下面画自己的；窗口为此加高 `TitleBar`（`guide/guide.go`）。

### 设置

10. `modelsFolder`（`settings/engines.go`）和 `export`（`settings/history.go`）在 goroutine 里调用 `mygo.Dialog.Open` 和 `mygo.Dialog.Save`，用 `mygo.RunOnMain` 把结果送回。两者都会阻塞到用户回答，而主线程负责绘制。

### 首次引导

11. `stepButton`（`guide/guide.go`）：“允许”调用 `RequestAccess`，由它开始录音，系统询问期间按钮保持禁用，因为 macOS 只在引擎第一次录音时询问“系统录音”权限。应用不弹自己的提示。
12. `permission`（`guide/permission.go`）在音频权限未授予时每 1.5 秒检查一次，因为用户可能在请求停止等待之后才回答系统提示。在系统设置里打开的权限要重新打开应用才生效，所以被拒绝时提供“重新打开”。
13. `part`（`guide/guide.go`）让一步里的各部分升起出现，不横向滑入：这一步的区域会滚动，会把从侧面进来的部分切掉。上一步立即消失，两者不会叠在一起。
14. `modelOption`（`guide/engines.go`）把模型的下载按钮做成图标，名字放在提示里：引导的列很窄，长语言里文字按钮会挤得模型名和需求换行。同一个按钮也继续已停止的下载，名字下的进度会说明。
15. `keycaps`（`guide/shortcuts.go`）按住修饰键时点亮它，读的是窗口的修饰键状态；主键只在快捷键触发后才亮：注册的全局快捷键在窗口看到之前就拿走了这个键。
16. `tryStep`（`guide/try.go`）在这一步出现时开始翻译。返回会停止；继续则保持运行，让引导结束时字幕已经开着。

### 字幕层

17. `windowOptions`（`overlay/overlay.go`）建的窗口覆盖工作区再加 `below`，字幕块按这块画布排布。在 macOS 和 Linux 上，`place`（`overlay/fit.go`）再把窗口收到所画内容的大小：栏的宽度，从最上面的字幕、提示或工具栏到字幕块底部，高度按 40 pt 取整，文字变化时很少需要改大小。显示实时字幕时会额外预留 1 句新行高度（不超过 `Shown`），换句滚动期间 700 ms 内保持窗口高度不变，静止 2 s 后才收缩：窗口尺寸一变 MyGo 就会中止进行中的位置过渡，达到句数上限开始淘汰旧句时会把字幕瞬间顶上去。什么都不画时停在字幕块周围，不透明度为 0。Wayland 窗口则停在整块画布上（26）；GNOME 上应用是 XWayland 下的 X11 窗口，和 macOS 一样收着。截图的窗口选择（⌘⇧5）只要指针下有窗口的图层就选中它，不管透明与否，并截下整个窗口；MyGo 把窗口画在一个图层里，所以盖满屏幕的窗口每次都被选中，截下整个屏幕，而不透明度为 0 的窗口会被跳过（2026-11-23）。悬停时仍然收着，因为截图选择时指针停在字幕上也算悬停；拖动时 `moveAhead` 在排版之前先移动窗口，字幕块在窗口里的位置就不变；在这一帧之后才移动的话，窗口带着按旧位置画的一帧一起移动，字幕块会抖。字幕列的高度取画布的高度而不是窗口的：窗口顶边移动时，每行在父元素里的位置不变；取窗口高度时，它会从旧位置滑过来（位置过渡），每次悬停都闪一下。`anchorBottomLeft`（`overlay/fit_darwin.go`）把 MyGo 的 `CAMetalLayer` 的 `contentsGravity` 设为 `topLeft`，因为这个图层是翻转的，在屏幕上就是左下角：新尺寸的一帧画好之前，上一帧留在原处，不会被拉伸。窗口有子窗口（面板、提示）时不动，因为 AppKit 会带着子窗口一起移动。窗口不超出画布，所以句子再多也不会比屏幕高，以前按文字大小定的窗口就会这样。在 GNOME 上，被置顶窗口盖住超过 60% 的新窗口，mutter 不给它焦点（`window_would_mostly_be_covered_by_always_above_window`，src/core/window.c），不管置顶窗口是什么类型，shell 改为提示“…已就绪”：铺满工作区的窗口盖住了从其他应用打开的每个新窗口（#185，2026-11-30）。在 KWin 上，比屏幕高的 layer surface 会被居中，比字幕排布的位置高 40 px。Windows 仍用整块窗口（它的截图工具没有测过），但比屏幕窄 `shortOfScreen`。Explorer 会把盖满整个屏幕的置顶窗口当成全屏应用：任务栏不再置顶，会被其他窗口盖住，自动隐藏的任务栏叫不出来，还会打开勿扰。任意一边短 1 像素就够了，而单独设窗口属性 `NonRudeHWND` 没有作用（#291，Windows 11 build 26300，2026-12-29）。`windowOptions` 用 `Position` 给出位置，因为 `X` 和 `Y` 都是 0 时 MyGo 会把窗口居中：Windows 上的字幕曾比排布的位置高 40 px。
18. `windowOptions` 同时设 `DisableFullScreen` 和 `SetVisibleOnAllWorkspaces`，MyGo 据此把它做成其他应用全屏空间的辅助窗口（egoist/mygo#309），这是 macOS 文档里显示在全屏应用之上的做法。
19. `toolWindow`（`overlay/window_windows.go`）在字幕层第一次显示前把它设成工具窗口（`WS_EX_TOOLWINDOW`）。Chromium 系浏览器和 Electron 应用在被它们认为不透明的窗口盖住时停止绘制（`IsWindowVisibleAndFullyOpaque`，ui/gfx/win/hwnd_util.cc），又看不出 DirectComposition 的透明；在字幕层里拖动会把它带到前台，下面的视频变黑（2026-10-28）。工具窗口会被跳过，也不出现在 Alt+Tab 里。
20. `toolWindow`（`overlay/window_linux.go`）调用 `gtk_window_set_accept_focus(false)`：X11 窗口管理器会把键盘交给被点击的窗口，或另一个窗口关闭时剩下的那个，字幕就会从视频那里抢走键盘，Tomoru 的其他窗口也会在它后面打开。点击和拖动照样收到。
21. `hasGlass`（`overlay/glass_darwin.go`）在第一次用到时才通过 `sync.Once` 查找 `NSGlassEffectView`，而不是在程序启动时，那时 AppKit 还没加载。`holdGlass`（`overlay/overlay.go`）从第一帧起在窗口角上保留一块 1 pt 的透明玻璃：在 macOS 26 上，进程一旦有不让录屏的窗口（`sharingType = none`），往已在屏幕上的窗口里加的玻璃在显示器上是黑的，截图里却正常，除非这个窗口从那以前一直留着一块玻璃。所以打开录屏时隐藏后，调整位置的框是黑的（#175）。在 Tomoru 之外用 AppKit 和 MyGo 窗口测过（2026-11-28）：重新设 `sharingType`、隐藏再显示窗口、改透明度或不透明、重绘，都不能让玻璃恢复；窗口从第一帧起有玻璃，之后加的玻璃就正常，把它去掉黑色又回来。1 pt 的玻璃看不出来。
22. `watchPointer`（`overlay/handles.go`）每 50 毫秒查询一次光标位置，因为让点击穿透的窗口收不到指针事件。只有指针在字幕块上停留 400 毫秒、且块里有内容时，块才接收鼠标，路过不触发。在只能看到自己窗口上指针的环境（`pointerUnseen`，Wayland），字幕层请引擎在翻译期间跟随指针（`watch-pointer`：GNOME Shell 通过 Tomoru 的扩展，KWin 通过脚本，#192），改为查询这个位置，所以锁定的字幕在那里也和别处一样能显示锁。引擎跟随之前（其他 Wayland 桌面，或扩展还没装、还没加载），未锁定的块只要有内容就接收鼠标，并相信自己的悬停状态。Wayland 窗口会收到指针离开的通知，所以只要指针在块上，不管停着还是在动，悬停都一直保持。XWayland 不会告诉 X11 窗口指针离开去了 Wayland 窗口，所以在那里指针静止 3 秒后悬停结束。锁定时无法显示锁，字幕和别处一样让所有点击穿透：为了看到指针而在锁周围接收鼠标的区域，也吞掉了那里的点击（#227）。GNOME Shell 扩展只在登录时加载，所以首次运行引导和字幕样式会在 GNOME 上提供安装。
23. 没有可抓的东西时 `watchPointer` 停下：定时器停止，直到 `View` 或 `SetLocked` 唤醒它，窗口忽略鼠标且不设输入区域，因为空的区域仍会让 MyGo 在 macOS 上跟踪每次鼠标移动、在 Windows 上每个系统时钟周期查询一次。按 50 毫秒空转时应用占一个核的 1.4%，停下后 0.0%（2026-11-20）。停下时先忽略鼠标再清除区域，唤醒时先设区域再接收鼠标：忽略优先于区域，没有区域等于整个窗口，反过来的顺序会有一瞬间拦下所有点击。
24. `capsule`（`overlay/handles.go`）让工具栏比字幕块深 12%：系统的玻璃对胶囊这么薄的面板提亮得更多，整块都是弯曲的边缘。同样深浅时，工具栏测得 (160, 154, 167)，字幕块 (134, 125, 145)（2026-10-21）。
25. `sceneMenu`（`overlay/handles.go`）用 `assets.Chevron` 标记菜单，而不是字符“▾”。系统字体没有这个字形时，后备字体更高的行把语言顶得比场景名高（Linux 上的 Noto Sans，#100）。
26. `follow`（`overlay/handles.go`）在手柄 `Dragged()` 时移动和缩放，而不是 `Pressed()`：指针离开元素时按下就结束了，窄的侧边手柄晚一帧跟上，立刻就会离开。Wayland 窗口收到的指针位置相对于窗口自己，所以 `cursor` 加上窗口的位置，`around`（`overlay/fit.go`）让它停在整块画布上：窗口跟着字幕块移动时，已经发出的事件还带着旧位置，字幕块只跟得上指针的一半，缩放时还会抖（Hyprland 0.57.2，2026-12-05：指针移动 200 pt，收着的窗口里字幕块移动 97 pt，整块画布上 200 pt；Plasma 6.8.2，2026-12-06：100 和 200 px，字幕块画在同一位置）。XWayland（GNOME）下 X11 给的是屏幕上的位置，窗口照样收着：整块画布让新窗口拿不到焦点（17，#185），加上窗口位置会把字幕移到另一块屏幕（#227）。
27. `fades`（`overlay/overlay.go`）只动画颜色（`Colors: true`）。过渡不指定时也会动画位置，控件会落在被拖动的字幕块后面。
28. `View`（`overlay/overlay.go`）在悬停或显示锁时让字幕块保持悬停开始时的高度，新文字在顶部裁掉，让工具栏或锁留在指针下。
29. `View` 每帧都构建工具栏，不悬停时不可见：MyGo 只在构建菜单按钮的那一帧送出菜单的选择，而场景菜单伸到字幕块下方，指针离开字幕块时悬停在选择之前就结束了。
30. `notePill`（`overlay/overlay.go`）只通过模糊出现和消失，因为它下面的系统玻璃不能缩放。它的位置随宽度移动，变宽时保持居中。

### 字幕

31. `presets`（`subtitle/subtitle.go`）每种字体是一份跨平台的字体族列表：先 macOS 的，再 Windows 的，再 Linux 的 Noto CJK，第一个有这个字形的来画。Windows 和 Linux 没有圆体 CJK 字体，所以那里的“圆体”由系统字体画。
32. `Scheme`（`subtitle/subtitle.go`）把颜色放在译文上，原文白色或灰色，因为人们读的是译文。
33. 一次只显示一句时，`Visible`（`subtitle/subtitle.go`）在识别下一句期间保留上一句的译文并调暗：它不是这一句的译文。已提交的行在流式译文完成前显示草稿，因为流开始时比草稿短，会把这行缩回几个词。
34. `Failure`（`subtitle/subtitle.go`）只在超时、停滞或连接失败（`net.OpError`）时说服务没有响应。Go 的 HTTP 客户端把每种失败都包成 `net.Error`，错误的 URL 也是。
35. `Align`（`subtitle/subtitle.go`）为实时文字提供左对齐：词出现在固定位置，行变长时不移动，这是 BBC 对实时字幕的要求。居中看起来像电影字幕。
36. `Draw`（`subtitle/subtitle.go`）把最新一句放在底部，视线停留的地方，旧的在上面、更淡。除了文字变长多出的部分，什么都不动，和滚动式实时字幕一样：新的一行把上面的平滑推上去，更上面的稍晚一点，像 Apple Music 的歌词，而且只上下移动。说完的句子折成长度相近的几行，像电影字幕；还在出现的随来随折。
37. `Draw` 把正在识别的句子显示成滚动的一行（“…”加最新的词），而不是逐词填满的第二行。
38. `line`（`subtitle/subtitle.go`）给每行标上语言，让汉字用那种语言的字形，中文界面里的日语读起来是日语。
39. `edgeShader`（`subtitle/subtitle.go`）一次着色器处理就从字形覆盖画出描边和阴影。每个偏移再画一遍文字，每遍都要复制一份字形，描边的角还会有缺口。
40. `gpuOnly`（`subtitle/subtitle.go`）在 MyGo 的内存渲染器（如测试中）里跳过描边，它会逐像素执行着色器；那里文字原样显示。

### 图片卡片、面板与名称

41. `Translated`（`shared/translation.go`，图片翻译卡片和划词翻译窗口共用）按 GitHub Flavored Markdown 解析，但不启用数学：对白里的美元符号是钱。
42. `lines`（`shared/translation.go`）用行尾两个空格保留译文的换行，而不是反斜杠，反斜杠在文字流入时会显示出来；代码块不动。
43. `foot`（`panel/panel.go`）把“退出”放在面板底栏，离顶栏的“暂停”远，免得误退出。
44. `CloudName`（`shared/names.go`）是 “Index-Translate 35B”，和本地模型一样按大小命名，不写“云端”：它免费、默认，而且只在云端。它的其他大小会写云端（`locales.EngineCloudSize`），因为本地模型也有这些大小。
45. `SourceMenu`（`shared/status.go`）是原生菜单，和 macOS 的弹出按钮一样：不会被窗口截断，应用多时可以滚动。
46. 在 Linux 上，图片卡片、它的大图和划词翻译窗口是 `Transparent` 的，`CornerRadius` 为 `kit.RadiusCard`（`shared/panel.go`）：MyGo 在那里只给透明、无装饰的窗口切圆角，而 macOS 和 Windows 11 自己会把这些面板做成圆角。它们在 Linux 上没有阴影。

### 会议模式

47. 会议模式（`Prefs.Meeting`）把悬浮字幕变成一块长面板（`overlay/meeting.go`），给开会时需要回看前几句的人用（#247）。它是字幕长大了，而不是一个要重新认识的新窗口：同样的玻璃、工具栏和字幕文字（`subtitle.Record`，用户的字体、颜色和描边），开着时悬浮字幕什么都不画。面板是独立的无边框窗口，记住自己的位置和大小（`StateKey` `meeting`），置顶，从不拿焦点，因为它放在会议窗口旁边：在 Windows 上它和悬浮字幕一样是不激活的工具窗口（`toolWindow`）。它用模糊玻璃，不用悬浮字幕的透明玻璃：一整页文字压在明亮的网页上，需要安静的底。
48. 面板的行是带 `FollowEnd` 的 `ui.List`：只构建可见的行，长会议也不费力；它跟着最新一句，用户往上滚就停下，滚回底部再继续跟随。往上滚时，一个小胶囊显示之后来了几句，点一下回到最新。
49. 面板文字默认是字幕字号的 90%（`Prefs.MeetingText`），一块面板能放下几句话，读起来仍像字幕；设置里的字幕字号同时改变两者。它的工具栏就是字幕的工具栏，没有自己的菜单：保存说过的话走历史记录，和字幕一样。两个工具栏上的设置按钮都打开设置窗口，而不是菜单栏面板：面板里的东西工具栏上已经有了。
50. 面板的工具栏多两个自己的按钮。Aa 在上方弹出一个气泡，滑块调面板文字，字幕字号的 60% 到 120%，拖动按 1%，点两边的 A 按 10%，点百分比回到 90%：往小调的余地更大，因为开面板多半是想看到更多；它放在工具栏而不是设置里，因为调的时候人正看着面板，而面板从不拿焦点，按键做不到。图钉让面板留在其他窗口之上，默认开；关掉（`Prefs.MeetingUnpinned`）后会议窗口可以盖住它。Tomoru 没有程序坞图标，Cmd+Tab 找不回被盖住的面板：菜单栏面板的“定位字幕”按钮可以，就像它在会议模式外显示字幕的框一样。它让面板浮起半秒（`raisedFor`），再以普通层级放回其他窗口前面：菜单栏面板关闭时，有些应用（比如 Dia）会在片刻后把自己的窗口再提到前面，盖过只是被排到前面的面板。MyGo 创建 `Panel` 窗口时总让它浮在上面，所以面板在创建后再设一次层级；在 Linux 上 `Panel` 窗口不管层级都浮在上面（GNOME 上是压在应用自己置顶的悬浮字幕之上的工具窗口，KDE 上是 layer shell 的 overlay 层），所以面板只在置顶时是 `Panel`，图钉一变就重建窗口（`panelFloats`）。原生 Wayland 窗口既不能自己定位，也不能不拿焦点地显示，所以在那里（KDE）面板始终置顶、没有图钉：不置顶的面板会出现在屏幕中间、抢走会议的焦点，还把位置存成 0,0（2026-12-19）。在 macOS 和 Windows 上，面板从自己画的四边和四角调大小（`resizeHandle`），关掉窗口本身的调大小：Windows 上可调大小的无边框窗口在画面外多一圈 8 px 的边框，Windows 11 会给它描边，位置和大小也因此偏移。在 Linux 上窗口从自己的边调大小（`nativeEdges`），MyGo 把拖动交给 mutter，或在每个指针事件上移动 layer surface，Tomoru 只加工具栏之上的底边和右下角，并把工具栏抬离窗口底部 5 px 的边（`nativeInset`），免得按钮的点击被边吃掉：它自己的左边和上边会让窗口在指针下移动，而那里移动之后指针位置是旧的（Wayland 给的是相对已移走的 surface，XWayland 不更新），于是跑飞或少走；改跟按下本身的移动又丢掉界面帧没报的移动（2026-12-19）。调大小不超出工作区：窗口越过屏幕边缘时 mutter 会把它推回来，而 `Bounds` 仍报 Tomoru 要的位置，下一次拖动就会跳。列表停在底部角之上，右下角不挡滚动条。在 XWayland 下指针移到 Wayland 窗口时面板收不到离开，所以那里工具栏在 `peekFor` 内没有移动就隐藏，和字幕一样。
51. 停止后面板仍留着，会议结束后还能往回翻。工具栏的关闭按钮停止翻译，并把面板藏到下次开始（`meetingShut`）或点“定位字幕”为止，会议模式保持开着（#256）：关掉面板就是结束会议，就像关掉通话窗口，不会在看不见的地方继续翻译。停止时自动藏起会拿走回看，启动时不显示又看不出会议模式开着。加了关闭按钮后，300 px 宽时工具栏挤得放不下场景名，所以面板最窄改为 320 px。

## 影响与取舍

字幕层很多地方取决于 MyGo 和各窗口系统如何对待让点击穿透的透明窗口；升级 MyGo 或支持新的桌面时，要在前面开着别的应用的情况下上屏检查。引导依赖 macOS 自己的权限提示和重启，只能人工测试。

## 证据

- `app/internal/ui/overlay/overlay_test.go`：`TestWindowOverFullScreen`、`TestWindowStartsOnItsFrame`、`TestFitsDrawing`、`TestToolbarLine`、`TestInputRegion`、`TestParks`、`TestWakesWatcher`、`TestSceneMenu`、`TestUnlock`；`app/internal/ui/overlay/fit_other_test.go`（Windows）：`TestNeverCoversScreen`。
- `app/internal/ui/subtitle/subtitle_test.go`：`TestVisible`、`TestFailure`、`TestBalance`。
- `app/internal/ui/shared/names_test.go`：引擎名称，包括 `CloudName`。
- `app/internal/ui/overlay/meeting_test.go`：`TestMeetingPanel`、`TestMeetingFollowsNewest`、`TestMeetingToolbarFitsNarrow`、`TestMeetingTextSizeAndPin`、`TestMeetingResizeSides`、`TestMeetingCloseStopsUntilNextStart`；`app/internal/ui/overlay/overlay_test.go`：`TestHiddenInMeetingMode`；`app/internal/core/transcript_test.go`：`TestTranscript`。
