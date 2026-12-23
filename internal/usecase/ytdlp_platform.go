package usecase

import "runtime"

// YTDLPToolsReplaceSupported reports whether Tools replace / cookie linkage can run.
// Windows is the primary platform. Linux is experimental and targets Proton's yt-dlp.exe.
func YTDLPToolsReplaceSupported() bool {
	return runtime.GOOS == "windows" || runtime.GOOS == "linux"
}
