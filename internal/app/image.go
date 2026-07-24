package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxImageBytes = 8 << 20

func newImageHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func downloadOpenAIImage(ctx context.Context, client *http.Client, ref OpenAIFileRef, alt, sourceType string) (*StoredImage, error) {
	parsed, err := url.Parse(ref.DownloadLink)
	if err != nil || parsed.Scheme != "https" || !allowedOpenAIImageHost(parsed.Hostname()) {
		return nil, &ValidationError{Message: "image download URL is not an allowed OpenAI file URL"}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create image request: %w", err)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download image: OpenAI returned status %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	if len(data) > maxImageBytes {
		return nil, &ValidationError{Message: "image must be 8 MB or smaller"}
	}
	extension, ok := detectImageExtension(data)
	if !ok {
		return nil, &ValidationError{Message: "image must contain valid JPEG, PNG, or WebP data"}
	}
	if sourceType == "" {
		sourceType = "uploaded"
	}
	if sourceType != "generated" && sourceType != "uploaded" {
		return nil, &ValidationError{Message: "image source type must be generated or uploaded"}
	}
	return &StoredImage{
		Data:       data,
		Extension:  extension,
		Alt:        alt,
		SourceType: sourceType,
	}, nil
}

func allowedOpenAIImageHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return host == "oaiusercontent.com" || strings.HasSuffix(host, ".oaiusercontent.com")
}

func detectImageExtension(data []byte) (string, bool) {
	switch {
	case len(data) >= 3 && bytes.Equal(data[:3], []byte{0xff, 0xd8, 0xff}):
		return ".jpg", true
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return ".png", true
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return ".webp", true
	default:
		return "", false
	}
}
