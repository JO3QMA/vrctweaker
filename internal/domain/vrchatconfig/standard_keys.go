package vrchatconfig

// StandardConfigJSONKeys are config.json keys owned by the main Config editor
// (camera, cache, rich presence, etc.). Particle limiter and legacy dynamic_bone
// keys are merged separately.
func StandardConfigJSONKeys() []string {
	return []string{
		"camera_res_width",
		"camera_res_height",
		"screenshot_res_width",
		"screenshot_res_height",
		"picture_output_folder",
		"picture_output_split_by_date",
		"fpv_steadycam_fov",
		"cache_directory",
		"cache_size",
		"cache_expiry_delay",
		"disableRichPresence",
	}
}
