package seed

import (
	"embed"
	"path"
	"strings"
)

// seedImageFS embeds the airline logo images into the service binary so the
// seeder can store them in Postgres as bytea (LogoData + LogoContentType) —
// the same shape admin uploads use — instead of bare URL strings. Embedding
// keeps the Docker image self-contained: no external /images volume is needed.
//
//go:embed images/*
var seedImageFS embed.FS

// loadSeedImage reads an embedded seed image by its URL or filename (e.g.
// "/images/flight/1.GarudaIndonesia.png") and returns the raw bytes + MIME
// type. Returns (nil, "") when the file isn't embedded, so the caller can fall
// back to URL-only behavior without failing the seed.
func loadSeedImage(urlOrName string) ([]byte, string) {
	name := path.Base(urlOrName)
	data, err := seedImageFS.ReadFile("images/" + name)
	if err != nil {
		return nil, ""
	}
	return data, contentTypeForImage(name)
}

// contentTypeForImage maps a file extension to its image MIME type.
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
