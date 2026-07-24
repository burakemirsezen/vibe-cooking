package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func TestDownloadOpenAIImageDecodesImageAndBuildsJPEGThumbnail(t *testing.T) {
	data := encodedPNG(t, 1200, 600)
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host != "files.oaiusercontent.com" {
			t.Fatalf("requested host = %q", request.URL.Host)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(data)),
			Header:     make(http.Header),
		}, nil
	})}

	storedImage, err := downloadOpenAIImage(context.Background(), client, OpenAIFileRef{
		MIMEType:     "image/png",
		DownloadLink: "https://files.oaiusercontent.com/file-123?signature=test",
	}, "A bowl of soup", "generated")
	if err != nil {
		t.Fatalf("downloadOpenAIImage() error = %v", err)
	}
	if storedImage.Extension != ".png" || storedImage.Alt != "A bowl of soup" || storedImage.SourceType != "generated" {
		t.Fatalf("image = %#v", storedImage)
	}
	thumbnail, format, err := image.Decode(bytes.NewReader(storedImage.ThumbnailData))
	if err != nil || format != "jpeg" || thumbnail.Bounds().Dx() != 640 || thumbnail.Bounds().Dy() != 320 {
		t.Fatalf("thumbnail format=%q bounds=%v error=%v", format, thumbnail.Bounds(), err)
	}
}

func TestDownloadOpenAIImageUsesDetectedFormatWhenMetadataDiffers(t *testing.T) {
	data := encodedJPEG(t, 2, 2)
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(data)),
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
	if image.Extension != ".jpg" {
		t.Fatalf("Extension = %q, want .jpg", image.Extension)
	}
}

func TestDownloadOpenAIImageAppliesJPEGEXIFOrientationToThumbnail(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if x < 20 {
				source.Set(x, y, color.RGBA{R: 255, A: 255})
			} else {
				source.Set(x, y, color.RGBA{B: 255, A: 255})
			}
		}
	}
	data := encodedJPEGImage(t, source)
	data = injectJPEGEXIFOrientation(t, data, 6)
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(data)),
			Header:     make(http.Header),
		}, nil
	})}

	storedImage, err := downloadOpenAIImage(context.Background(), client, OpenAIFileRef{
		DownloadLink: "https://files.oaiusercontent.com/oriented-image",
	}, "", "uploaded")
	if err != nil {
		t.Fatalf("downloadOpenAIImage() error = %v", err)
	}
	if !bytes.Equal(storedImage.Data, data) {
		t.Fatal("downloadOpenAIImage() changed the original JPEG bytes")
	}
	thumbnail, err := jpeg.Decode(bytes.NewReader(storedImage.ThumbnailData))
	if err != nil {
		t.Fatal(err)
	}
	if got := thumbnail.Bounds().Size(); got != (image.Point{X: 20, Y: 40}) {
		t.Fatalf("thumbnail size = %v, want (20,40)", got)
	}
	assertMostlyColor(t, thumbnail.At(10, 8), "red")
	assertMostlyColor(t, thumbnail.At(10, 32), "blue")
}

func TestJPEGEXIFOrientationSafelyDefaultsToOne(t *testing.T) {
	validJPEG := encodedJPEG(t, 2, 2)
	invalidCount := injectJPEGEXIFOrientation(t, validJPEG, 6)
	binary.LittleEndian.PutUint32(invalidCount[26:30], 2)
	tests := map[string][]byte{
		"missing EXIF":        validJPEG,
		"truncated JPEG":      {0xff, 0xd8, 0xff, 0xe1, 0x00},
		"short EXIF payload":  {0xff, 0xd8, 0xff, 0xe1, 0x00, 0x08, 'E', 'x', 'i', 'f', 0, 0},
		"invalid IFD offset":  injectJPEGAPP1(t, validJPEG, []byte{'E', 'x', 'i', 'f', 0, 0, 'I', 'I', 42, 0, 0xff, 0xff, 0xff, 0xff}),
		"invalid value count": invalidCount,
		"invalid orientation": injectJPEGEXIFOrientation(t, validJPEG, 9),
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if got := jpegEXIFOrientation(data); got != 1 {
				t.Fatalf("jpegEXIFOrientation() = %d, want 1", got)
			}
		})
	}
}

func TestOrientImageSupportsAllEXIFOrientations(t *testing.T) {
	source := image.NewGray(image.Rect(0, 0, 2, 3))
	for index, value := range []uint8{1, 2, 3, 4, 5, 6} {
		source.SetGray(index%2, index/2, color.Gray{Y: value})
	}
	tests := map[uint16][][]uint8{
		1: {{1, 2}, {3, 4}, {5, 6}},
		2: {{2, 1}, {4, 3}, {6, 5}},
		3: {{6, 5}, {4, 3}, {2, 1}},
		4: {{5, 6}, {3, 4}, {1, 2}},
		5: {{1, 3, 5}, {2, 4, 6}},
		6: {{5, 3, 1}, {6, 4, 2}},
		7: {{6, 4, 2}, {5, 3, 1}},
		8: {{2, 4, 6}, {1, 3, 5}},
	}
	for orientation, want := range tests {
		t.Run(fmt.Sprintf("orientation %d", orientation), func(t *testing.T) {
			oriented := orientImage(source, orientation)
			if oriented.Bounds().Dx() != len(want[0]) || oriented.Bounds().Dy() != len(want) {
				t.Fatalf("bounds = %v, want %dx%d", oriented.Bounds(), len(want[0]), len(want))
			}
			for y := range want {
				for x := range want[y] {
					if got := color.GrayModel.Convert(oriented.At(x, y)).(color.Gray).Y; got != want[y][x] {
						t.Fatalf("pixel (%d,%d) = %d, want %d", x, y, got, want[y][x])
					}
				}
			}
		})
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

func TestValidateImageRejectsTruncatedSignatureAndExcessivePixels(t *testing.T) {
	for name, data := range map[string][]byte{
		"JPEG": {0xff, 0xd8, 0xff},
		"PNG":  {0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a},
		"WebP": []byte("RIFF1234WEBP"),
	} {
		if _, _, err := validateAndDecodeImage(data); err == nil {
			t.Fatalf("validateAndDecodeImage() accepted truncated %s", name)
		}
	}
	data := encodedPNG(t, 20, 20)
	if _, _, err := validateAndDecodeImage(data); err != nil {
		t.Fatalf("validateAndDecodeImage() rejected small image: %v", err)
	}
	if validImageDimensions(4_000, 3_001) {
		t.Fatal("validImageDimensions() accepted image over pixel cap")
	}
	if !validImageDimensions(4_000, 3_000) {
		t.Fatal("validImageDimensions() rejected image at 12 MP cap")
	}
}

func TestJPEGThumbnailCompositesTransparencyOnWhite(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	thumbnailData, err := makeJPEGThumbnail(source)
	if err != nil {
		t.Fatal(err)
	}
	thumbnail, err := jpeg.Decode(bytes.NewReader(thumbnailData))
	if err != nil {
		t.Fatal(err)
	}
	red, green, blue, _ := thumbnail.At(4, 4).RGBA()
	if red < 0xf000 || green < 0xf000 || blue < 0xf000 {
		t.Fatalf("transparent pixel = (%04x, %04x, %04x), want white background", red, green, blue)
	}
}

func TestValidateImageFullyDecodesWebP(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString("UklGRrIBAABXRUJQVlA4TKUBAAAvSsAYAA8w//M///MfeJAkbXvaSG7m8Q3GfYSBJekwQztm/IcZlgwnmWImn2BK7aFmBtnVir6q//8VOkFE/xm4baTIu8c48ArEo6+B3zFKYln3pqClSCKX0begFTAXFOLXHSyF8cCNcZEG4OywuA4KVVfJCiArU7GAgJI8+lJP/OKMT/fBAjevg1cYB7YVkFuWga2lyPi5I0HFy5YTpWIHg0RZpkniRVW9odHAKOwosWuOGdxIyn2OvaCDvhg/we6TwadPBPbqBV58MsLmMJ8yZnOWk8SRz4N+QoyPL+MnamzMvcE1rHNEr91F9GKZPVUcS9w7PhhH36suB9qPeYb/oLk6cuTiJ0wOK3m5h1cKjW6EVZCYMK7dxcKCBdgP9HkKr9gkAO2P8GKZGWVdIAatQa+1IDpt6qyorVwdy01xdW8Jkfk6xjEXmVQQ+HQdFr6OKhIN34dXWq0+0qr6EJSCeeVLH9+gvGTLyqM65PQ44ihzlTXxQKjKbAvshXgir7Lil9w4L2bvMycmjQcqXaMCO6BlY28i+FOLzbfI1vEqxAhotocAAA==")
	if err != nil {
		t.Fatal(err)
	}
	decoded, extension, err := validateAndDecodeImage(data)
	if err != nil || extension != ".webp" || decoded.Bounds().Empty() {
		t.Fatalf("validateAndDecodeImage(WebP) extension=%q bounds=%v error=%v", extension, decoded.Bounds(), err)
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

func encodedPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func encodedJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	value := image.NewRGBA(image.Rect(0, 0, width, height))
	value.Set(0, 0, color.White)
	return encodedJPEGImage(t, value)
}

func encodedJPEGImage(t *testing.T, value image.Image) []byte {
	t.Helper()
	var data bytes.Buffer
	if err := jpeg.Encode(&data, value, nil); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func injectJPEGEXIFOrientation(t *testing.T, data []byte, orientation uint16) []byte {
	t.Helper()
	tiff := make([]byte, 26)
	copy(tiff, []byte{'I', 'I', 42, 0, 8, 0, 0, 0})
	binary.LittleEndian.PutUint16(tiff[8:10], 1)
	binary.LittleEndian.PutUint16(tiff[10:12], 0x0112)
	binary.LittleEndian.PutUint16(tiff[12:14], 3)
	binary.LittleEndian.PutUint32(tiff[14:18], 1)
	binary.LittleEndian.PutUint16(tiff[18:20], orientation)
	return injectJPEGAPP1(t, data, append([]byte{'E', 'x', 'i', 'f', 0, 0}, tiff...))
}

func injectJPEGAPP1(t *testing.T, data, payload []byte) []byte {
	t.Helper()
	if len(data) < 2 || !bytes.Equal(data[:2], []byte{0xff, 0xd8}) {
		t.Fatal("encoded test image is not a JPEG")
	}
	segment := make([]byte, 4+len(payload))
	segment[0], segment[1] = 0xff, 0xe1
	binary.BigEndian.PutUint16(segment[2:4], uint16(len(payload)+2))
	copy(segment[4:], payload)
	return append(append(append([]byte{}, data[:2]...), segment...), data[2:]...)
}

func assertMostlyColor(t *testing.T, value color.Color, want string) {
	t.Helper()
	red, green, blue, _ := value.RGBA()
	switch want {
	case "red":
		if red < 0xc000 || green > 0x3000 || blue > 0x3000 {
			t.Fatalf("pixel = (%04x, %04x, %04x), want red", red, green, blue)
		}
	case "blue":
		if blue < 0xc000 || red > 0x3000 || green > 0x3000 {
			t.Fatalf("pixel = (%04x, %04x, %04x), want blue", red, green, blue)
		}
	}
}
