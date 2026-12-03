package helpers

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrUnsupportedFileType = errors.New("unsupported file type")

var allowedExtensions = map[string]struct{}{
	// Documents
	".pdf":  {},
	".txt":  {},
	".csv":  {},
	".doc":  {},
	".docx": {},
	".xls":  {},
	".xlsx": {},
	".ppt":  {},
	".pptx": {},

	// Images
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".gif":  {},
	".webp": {},
	".bmp":  {},
	".svg":  {},

	// Archives
	".zip": {},
	".rar": {},
	".7z":  {},
	".tar": {},
	".gz":  {},

	// Audio
	".mp3": {},
	".wav": {},
	".ogg": {},
	".m4a": {},

	// Video
	".mp4":  {},
	".webm": {},
	".mov":  {},
	".mkv":  {},
}

func ValidateFileExtension(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))

	if ext == "" {
		return ErrUnsupportedFileType
	}

	if _, ok := allowedExtensions[ext]; !ok {
		return ErrUnsupportedFileType
	}

	return nil
}