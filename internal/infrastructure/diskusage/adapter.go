package diskusage

// Service implements directory and volume measurement for usecase wiring.
type Service struct{}

// DirSize delegates to package-level DirSize.
func (Service) DirSize(path string) (int64, error) {
	return DirSize(path)
}

// VolumeBytes delegates to package-level VolumeBytes.
func (Service) VolumeBytes(path string) (total, free int64, err error) {
	return VolumeBytes(path)
}
