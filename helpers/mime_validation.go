package helpers

import (
	"mime"
	"path/filepath"
	"strings"
)

var extensionMIMETypes = map[string][]string{
	".pdf":  {"application/pdf"},
	".txt":  {"text/plain"},
	".csv":  {"text/plain", "text/csv", "application/csv"},
	".doc":  {"application/msword"},
	".docx": {"application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
	".xls":  {"application/vnd.ms-excel"},
	".xlsx": {"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
	".ppt":  {"application/vnd.ms-powerpoint"},
	".pptx": {"application/vnd.openxmlformats-officedocument.presentationml.presentation"},

	".jpg":  {"image/jpeg"},
	".jpeg": {"image/jpeg"},
	".png":  {"image/png"},
	".gif":  {"image/gif"},
	".webp": {"image/webp"},
	".bmp":  {"image/bmp"},
	".svg":  {"image/svg+xml"},

	".zip": {"application/zip", "application/x-zip-compressed"},
	".rar": {"application/vnd.rar", "application/x-rar-compressed"},
	".7z":  {"application/x-7z-compressed"},
	".tar": {"application/x-tar"},
	".gz":  {"application/gzip", "application/x-gzip"},

	".mp3":  {"audio/mpeg"},
	".wav":  {"audio/wav", "audio/x-wav"},
	".ogg":  {"audio/ogg"},
	".m4a":  {"audio/mp4", "audio/x-m4a"},
	".mp4":  {"video/mp4"},
	".webm": {"video/webm"},
	".mov":  {"video/quicktime"},
	".mkv":  {"video/x-matroska"},
}

func ValidateFileMIMEType(filename, detectedType string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	allowedTypes, ok := extensionMIMETypes[ext]

	if !ok {
		return false
	}

	detectedType, _, err := mime.ParseMediaType(detectedType)
	if err != nil {
		return false
	}

	detectedType = strings.ToLower(detectedType)

	for _, allowed := range allowedTypes {
		if detectedType == allowed {
			return true
		}
	}

	return false
}