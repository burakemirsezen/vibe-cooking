package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func TestDownloadOpenAIImageAcceptsValidWebP(t *testing.T) {
	webp := append([]byte("RIFF1234WEBP"), []byte("image data")...)
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host != "files.oaiusercontent.com" {
			t.Fatalf("requested host = %q", request.URL.Host)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(webp))),
			Header:     make(http.Header),
		}, nil
	})}

	image, err := downloadOpenAIImage(context.Background(), client, OpenAIFileRef{
		MIMEType:     "image/webp",
		DownloadLink: "https://files.oaiusercontent.com/file-123?signature=test",
	}, "A bowl of soup", "generated")
	if err != nil {
		t.Fatalf("downloadOpenAIImage() error = %v", err)
	}
	if image.Extension != ".webp" || image.Alt != "A bowl of soup" || image.SourceType != "generated" {
		t.Fatalf("image = %#v", image)
	}
}

func TestDownloadOpenAIImageUsesDetectedFormatWhenMetadataDiffers(t *testing.T) {
	webp := append([]byte("RIFF1234WEBP"), []byte("image data")...)
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(webp))),
			Header:     make(http.Header),
		}, nil
	})}

	image, err := downloadOpenAIImage(context.Background(), client, OpenAIFileRef{
		MIMEType:     "image/png",
		DownloadLink: "https://files.oaiusercontent.com/file-456",
	}, "A bowl of rice", "generated")
	if err != nil {
		t.Fatalf("downloadOpenAIImage() error = %v", err)
	}
	if image.Extension != ".webp" {
		t.Fatalf("Extension = %q, want .webp", image.Extension)
	}
}

func TestDownloadOpenAIImageRejectsUntrustedHost(t *testing.T) {
	_, err := downloadOpenAIImage(context.Background(), http.DefaultClient, OpenAIFileRef{
		MIMEType:     "image/png",
		DownloadLink: "https://example.com/image.png",
	}, "", "uploaded")
	if err == nil {
		t.Fatal("downloadOpenAIImage() error = nil, want validation error")
	}
}

func TestDetectImageExtensionRejectsInvalidData(t *testing.T) {
	if _, ok := detectImageExtension([]byte("not an image")); ok {
		t.Fatal("detectImageExtension() accepted invalid image data")
	}
}

func TestOpenAIFileRefAcceptsSchemaStringPlaceholder(t *testing.T) {
	var refs []OpenAIFileRef
	if err := json.Unmarshal([]byte(`["file-123"]`), &refs); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if len(refs) != 1 || refs[0].ID != "file-123" {
		t.Fatalf("refs = %#v", refs)
	}
}
