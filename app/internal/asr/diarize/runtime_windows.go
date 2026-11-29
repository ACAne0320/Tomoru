//go:build windows

package diarize

import "strings"

func source() runtimeAsset {
	return runtimeAsset{"nemo-speech-0.3.0-windows-x86_64-cpu.zip", "4ed9740e361e4653f56c3dce7d1e81883a1c8b831c1bd7d01567fff1130b5b05", true}
}

func libFile() string { return "nemo_speech_asr_c.dll" }

func wanted(name string) bool { return strings.HasSuffix(name, ".dll") }
