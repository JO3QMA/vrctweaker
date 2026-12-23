//go:build !windows

package usecase

func localYTDLPFileVersionString(exePath string) string {
	return localYTDLPFileVersionFromPE(exePath)
}
