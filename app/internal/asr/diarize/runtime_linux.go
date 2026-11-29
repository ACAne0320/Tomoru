//go:build linux

package diarize

import "strings"

func source() runtimeAsset {
	return runtimeAsset{"nemo-speech-0.3.0-linux-x86_64-cpu.tar.gz", "255f12b722ab15b2a38a51cf125d56e3fa97058b528f7e895b39d6a473deb06e", false}
}

func libFile() string { return "libnemo_speech_asr_c.so" }

func wanted(name string) bool { return strings.Contains(name, ".so") }
