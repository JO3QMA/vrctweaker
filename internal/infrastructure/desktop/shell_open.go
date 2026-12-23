package desktop

// OpenFolderInFileManager opens an existing directory in the OS file manager.
func OpenFolderInFileManager(dir string) error {
	abs, err := ValidateDirectory(dir)
	if err != nil {
		return err
	}
	return openFolderPlatform(abs)
}

// OpenFileWithDefaultApp opens an existing regular file with the OS default application.
func OpenFileWithDefaultApp(path string) error {
	abs, err := ValidateRegularFile(path)
	if err != nil {
		return err
	}
	return openFilePlatform(abs)
}

// RevealInFileManager opens a file manager focused on the given file when the OS supports it.
func RevealInFileManager(path string) error {
	abs, err := ValidateRegularFile(path)
	if err != nil {
		return err
	}
	return revealPlatform(abs)
}
