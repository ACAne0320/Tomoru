package models

import "runtime"

const DiarizerID = "nemotron-diarization"

const nemoSpeechTag = "v0.4.0"

var nemoSpeech = []string{
	"https://github.com/NVIDIA/NeMo-Speech.cpp/releases/download/" + nemoSpeechTag,
	"https://modelscope.cn/models/ACAne0320/NeMo-Speech.cpp/resolve/master/" + nemoSpeechTag,
}

func runtimeArchive(gpu bool) (File, bool) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "darwin/arm64":
		return File{"nemo-speech-0.4.0-macos-aarch64-metal.tar.gz", 7201714, "0062fde374788ef9dd723154d8f07c4e208520678e8273adaf562d4682887a09"}, true
	case "windows/amd64":
		if gpu {
			return File{"nemo-speech-0.4.0-windows-x86_64-vulkan.zip", 21832854, "b235e28dfb9b004e5211c7cdcc666497b7cdfe33f80d301e2a008917e0351ec0"}, true
		}
		return File{"nemo-speech-0.4.0-windows-x86_64-cpu.zip", 7921002, "4b63d229e79ac286db87f9363e319eba04054011c8b6b03db7efbfcaf2634918"}, true
	case "windows/arm64":
		return File{"nemo-speech-0.4.0-windows-aarch64-cpu.zip", 7039366, "6de6bbc83bfee70e2709ecf8872ae89a0a9665afb9cd8dc1b44b25151cc823aa"}, true
	case "linux/amd64":
		if gpu {
			return File{"nemo-speech-0.4.0-linux-x86_64-vulkan.tar.gz", 18836567, "b142c2091143622086aeff41dbef3981de402b8b104d5aa5de0f233e6fff6dcd"}, true
		}
		return File{"nemo-speech-0.4.0-linux-x86_64-cpu.tar.gz", 8746220, "1cb7836283671914dc3148dba30ddf56a213a02309db26441856643fa4e82739"}, true
	case "linux/arm64":
		return File{"nemo-speech-0.4.0-linux-aarch64-cpu.tar.gz", 8215281, "e8d6b3bf345ff29b2d635429782db5dc1fd47ff54161ec0b1014f9ec26ff7996"}, true
	}
	return File{}, false
}

func Diarizer(gpu bool) Model {
	m := Model{
		ID: DiarizerID, Family: "Nemotron", Label: "3 Diarization", Dir: "nemotron-diarization",
		Repo: "nvidia/Nemotron-3-Diarization", Rev: "main",
		ModelScope: "nv-community/Nemotron-3-Diarization", MSRev: "master",
		Files: []File{
			{"Nemotron-3-Diarization.q8_0.gguf", 107012128, "08456d9e22cd9a323c0364d98375f3746d6e68507ebb705cd46438c534c7a3a1"},
		},
	}
	if a, ok := runtimeArchive(gpu); ok {
		m.Archive = &Archive{Name: a.Name, Size: a.Size, SHA256: a.SHA256, Links: links(a.Name), Version: nemoSpeechTag}
	}
	for _, f := range m.Files {
		m.Size += f.Size
	}
	if m.Archive != nil {
		m.Size += m.Archive.Size
	}
	return m
}

func Diarized() bool {
	_, ok := runtimeArchive(false)
	return ok
}

func links(name string) []string {
	out := make([]string, len(nemoSpeech))
	for i, base := range nemoSpeech {
		out[i] = base + "/" + name
	}
	return out
}
