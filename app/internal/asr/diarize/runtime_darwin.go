//go:build darwin

package diarize

import "strings"

func source() runtimeAsset {
	return runtimeAsset{"nemo-speech-0.3.0-macos-aarch64-metal.tar.gz", "2b972ed8b5dba07492212acf8cb75cbf34ecb141198ffa1997febe84b7c4d9ed", false}
}

func libFile() string { return "libnemo_speech_asr_c.dylib" }

func wanted(name string) bool { return strings.HasSuffix(name, ".dylib") }
