package config

import (
	"net/url"
	"os"
	"strings"
)

type UploadConfig struct {
	ImageUploadPath string
	MaxFileSize     int64
	AllowedFormats  []string
	ImageBaseURL    string
}

func GetUploadConfig() UploadConfig {
	minioCfg := GetMinioConfig()
	imageBaseURL := strings.TrimRight(minioCfg.PublicURL, "/") + "/" + minioCfg.Bucket

	return UploadConfig{
		ImageUploadPath: "./uploads/soal",
		MaxFileSize:     5 * 1024 * 1024,
		AllowedFormats:  []string{"jpg", "jpeg", "png", "gif", "webp"},
		ImageBaseURL:    imageBaseURL,
	}
}

// ImageURL resolves a stored image name to a public URL.
func (c UploadConfig) ImageURL(folder, filename string) string {
	if filename == "" {
		return ""
	}
	if u, err := url.Parse(filename); err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https") {
		return filename
	}
	return c.ImageBaseURL + "/" + folder + "/" + url.PathEscape(filename)
}

func GetSoalImageSourceURL() string {
	url := os.Getenv("SOAL_IMAGE_SOURCE_URL")
	if url == "" {
		url = "https://apps.smkn2semarang.sch.id/ujian/soal/"
	}
	return strings.TrimRight(url, "/") + "/"
}
