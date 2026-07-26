package media

// PreferredExt picks a file extension for a format.
func (f Format) PreferredExt() string {
	if f.Ext != "" {
		ext := f.Ext
		if ext[0] != '.' {
			ext = "." + ext
		}
		return ext
	}
	switch {
	case f.HasVideo && !f.HasAudio:
		return ".mp4"
	case f.HasVideo:
		return ".mp4"
	case f.HasAudio:
		return ".m4a"
	default:
		return ".bin"
	}
}

// IsAudioOnly reports whether the format carries audio without video.
func (f Format) IsAudioOnly() bool {
	return f.HasAudio && !f.HasVideo
}

// IsVideo reports whether the format carries a video stream.
func (f Format) IsVideo() bool {
	return f.HasVideo
}
