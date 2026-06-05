package seed

import (
	"embed"
	"path"
	"strings"
)


//go:embed images/*
var seedImageFS embed.FS


func loadSeedImage(urlOrName string) ([]byte, string) {
	name := path.Base(urlOrName)
	data, err := seedImageFS.ReadFile("images/" + name)
	if err != nil {
		return nil, ""
	}
	return data, contentTypeForImage(name)
}


func contentTypeForImage(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}
