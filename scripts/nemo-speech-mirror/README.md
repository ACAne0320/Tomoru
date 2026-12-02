---
license: apache-2.0
---

# NeMo-Speech.cpp release mirror

A mirror of the [NVIDIA/NeMo-Speech.cpp](https://github.com/NVIDIA/NeMo-Speech.cpp) GitHub releases, for people who cannot reach GitHub quickly. It is maintained by [Tomoru](https://github.com/ACAne0320/Tomoru), not by NVIDIA, and synced from GitHub once a day.

- Each release is in a folder named after its tag (`v0.3.0/`). Its files are the upstream assets, byte for byte, under the same names. Prereleases such as `nightly` are not mirrored.
- Every asset except the CUDA builds is here. The CUDA builds bundle NVIDIA's CUDA libraries, which come under the CUDA EULA rather than Apache-2.0; get them from GitHub.
- Each archive comes with the upstream `.sha256` file, and newer releases also with `SHA256SUMS`, which lists the CUDA builds that are not here too: check with `sha256sum -c <archive>.sha256` or `sha256sum -c --ignore-missing SHA256SUMS`.
- NeMo-Speech.cpp is licensed under Apache-2.0 (`LICENSE`).

# NeMo-Speech.cpp 发布镜像

[NVIDIA/NeMo-Speech.cpp](https://github.com/NVIDIA/NeMo-Speech.cpp) GitHub Release 的镜像，方便连不上或连 GitHub 很慢的用户下载。由 [Tomoru](https://github.com/ACAne0320/Tomoru) 维护，不是 NVIDIA 官方，每天从 GitHub 同步一次。

- 每个版本一个目录，用版本标签命名（`v0.3.0/`），文件和上游逐字节相同，文件名不变。`nightly` 这类预发布版本不镜像。
- 除了 CUDA 版本都在这里。CUDA 版本打包了 NVIDIA 的 CUDA 库，适用 CUDA EULA 而不是 Apache-2.0，请到 GitHub 下载。
- 每个压缩包都带着上游的 `.sha256` 文件，较新的版本还有 `SHA256SUMS`（里面也列着这里没有的 CUDA 包）。校验：`sha256sum -c <压缩包>.sha256` 或 `sha256sum -c --ignore-missing SHA256SUMS`。
- NeMo-Speech.cpp 使用 Apache-2.0 许可证（`LICENSE`）。
