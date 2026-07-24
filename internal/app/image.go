package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	standarddraw "image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxImageBytes = 8 << 20

const (
	maxImageDimension = 8_192
	maxImagePixels    = 12_000_000
	thumbnailMaxSize  = 640
)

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
	decoded, extension, err := validateAndDecodeImage(data)
	if err != nil {
		return nil, err
	}
	if extension == ".jpg" {
		decoded = orientImage(decoded, jpegEXIFOrientation(data))
	}
	thumbnail, err := makeJPEGThumbnail(decoded)
	if err != nil {
		return nil, fmt.Errorf("generate image thumbnail: %w", err)
	}
	if sourceType == "" {
		sourceType = "uploaded"
	}
	if sourceType != "generated" && sourceType != "uploaded" {
		return nil, &ValidationError{Message: "image source type must be generated or uploaded"}
	}
	return &StoredImage{
		Data: data, Extension: extension, ThumbnailData: thumbnail, Alt: alt, SourceType: sourceType,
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

func validateAndDecodeImage(data []byte) (image.Image, string, error) {
	extension, ok := detectImageExtension(data)
	if !ok {
		return nil, "", &ValidationError{Message: "image must contain valid JPEG, PNG, or WebP data"}
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || formatExtension(format) != extension {
		return nil, "", &ValidationError{Message: "image must contain valid JPEG, PNG, or WebP data"}
	}
	if !validImageDimensions(config.Width, config.Height) {
		return nil, "", &ValidationError{Message: "image dimensions are too large"}
	}
	decoded, decodedFormat, err := image.Decode(bytes.NewReader(data))
	if err != nil || decodedFormat != format {
		return nil, "", &ValidationError{Message: "image must contain valid JPEG, PNG, or WebP data"}
	}
	return decoded, extension, nil
}

func validImageDimensions(width, height int) bool {
	return width > 0 && height > 0 && width <= maxImageDimension && height <= maxImageDimension && int64(width)*int64(height) <= maxImagePixels
}

func formatExtension(format string) string {
	switch format {
	case "jpeg":
		return ".jpg"
	case "png":
		return ".png"
	case "webp":
		return ".webp"
	default:
		return ""
	}
}

func jpegEXIFOrientation(data []byte) uint16 {
	if len(data) < 2 || data[0] != 0xff || data[1] != 0xd8 {
		return 1
	}
	for offset := 2; offset < len(data); {
		if data[offset] != 0xff {
			return 1
		}
		for offset < len(data) && data[offset] == 0xff {
			offset++
		}
		if offset >= len(data) {
			return 1
		}
		marker := data[offset]
		offset++
		if marker == 0xd9 || marker == 0xda {
			return 1
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd7 {
			continue
		}
		if offset+2 > len(data) {
			return 1
		}
		length := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if length < 2 || length > len(data)-offset {
			return 1
		}
		payload := data[offset+2 : offset+length]
		if marker == 0xe1 && len(payload) >= 6 && bytes.Equal(payload[:6], []byte("Exif\x00\x00")) {
			if orientation, ok := tiffOrientation(payload[6:]); ok {
				return orientation
			}
		}
		offset += length
	}
	return 1
}

func tiffOrientation(data []byte) (uint16, bool) {
	if len(data) < 8 {
		return 0, false
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, false
	}
	if order.Uint16(data[2:4]) != 42 {
		return 0, false
	}
	ifdOffset := uint64(order.Uint32(data[4:8]))
	if ifdOffset > uint64(len(data)-2) {
		return 0, false
	}
	ifd := int(ifdOffset)
	entryCount := int(order.Uint16(data[ifd : ifd+2]))
	if entryCount > (len(data)-ifd-2)/12 {
		return 0, false
	}
	for index := 0; index < entryCount; index++ {
		entry := data[ifd+2+index*12 : ifd+14+index*12]
		if order.Uint16(entry[:2]) != 0x0112 || order.Uint16(entry[2:4]) != 3 {
			continue
		}
		if order.Uint32(entry[4:8]) != 1 {
			return 0, false
		}
		orientation := order.Uint16(entry[8:10])
		return orientation, orientation >= 1 && orientation <= 8
	}
	return 0, false
}

type orientedImage struct {
	source      image.Image
	orientation uint16
	bounds      image.Rectangle
}

func orientImage(source image.Image, orientation uint16) image.Image {
	if orientation <= 1 || orientation > 8 {
		return source
	}
	size := source.Bounds().Size()
	if orientation >= 5 {
		size.X, size.Y = size.Y, size.X
	}
	return &orientedImage{source: source, orientation: orientation, bounds: image.Rectangle{Max: size}}
}

func (value *orientedImage) ColorModel() color.Model { return value.source.ColorModel() }
func (value *orientedImage) Bounds() image.Rectangle { return value.bounds }

func (value *orientedImage) At(x, y int) color.Color {
	sourceBounds := value.source.Bounds()
	width, height := sourceBounds.Dx(), sourceBounds.Dy()
	var sourceX, sourceY int
	switch value.orientation {
	case 2:
		sourceX, sourceY = width-1-x, y
	case 3:
		sourceX, sourceY = width-1-x, height-1-y
	case 4:
		sourceX, sourceY = x, height-1-y
	case 5:
		sourceX, sourceY = y, x
	case 6:
		sourceX, sourceY = y, height-1-x
	case 7:
		sourceX, sourceY = width-1-y, height-1-x
	case 8:
		sourceX, sourceY = width-1-y, x
	}
	return value.source.At(sourceBounds.Min.X+sourceX, sourceBounds.Min.Y+sourceY)
}

func makeJPEGThumbnail(source image.Image) ([]byte, error) {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width > thumbnailMaxSize || height > thumbnailMaxSize {
		scale := float64(thumbnailMaxSize) / float64(max(width, height))
		width = max(1, int(float64(width)*scale))
		height = max(1, int(float64(height)*scale))
	}
	thumbnail := image.NewRGBA(image.Rect(0, 0, width, height))
	standarddraw.Draw(thumbnail, thumbnail.Bounds(), &image.Uniform{C: color.White}, image.Point{}, standarddraw.Src)
	xdraw.CatmullRom.Scale(thumbnail, thumbnail.Bounds(), source, bounds, xdraw.Over, nil)
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, thumbnail, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}
