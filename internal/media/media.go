// Package media validates and transforms JPEG, PNG, BMP, GIF and WebP uploads.
// Build with CGO_ENABLED=0 and -tags nodynamic to use only the transpiled Go
// libwebp encoder, never a host shared library. Decoding always uses Go codecs.
package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	webpenc "github.com/gen2brain/webp"
	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
)

const (
	maxBytes           = 16 << 20
	maxDimension       = 12_000
	maxPixels          = 16_000_000
	maxFrames          = 256
	maxAnimationPixels = 64_000_000
	thumbEdge          = 480
)

var (
	// ErrAnimated indicates a requested conversion would discard animation.
	ErrAnimated = errors.New("media: animated images require original format")
	// ErrLimit indicates an input, decoded image or encoded output over budget.
	ErrLimit   = errors.New("media: image exceeds size or complexity limit")
	errInvalid = errors.New("media: invalid image")
)

// Result describes the stored image and a JPEG preview of its first frame.
type Result struct {
	Data, Thumb   []byte
	Ext           string
	Width, Height int
}

// Process accepts at most 16 MiB, 12,000 pixels per axis and 16 MP per canvas.
// GIF and animated WebP are limited to 256 frames and 64 MP of total canvases.
// JPEG is limited to 64 start-of-scan markers. APNG is unsupported. Thumbnails
// fit within 480x480 without upscaling; partial frames sit on transparent black
// before compositing onto white, ignoring animation background hints.
//
// "original" and "" return data itself, retaining metadata (including GPS),
// animation and any other embedded content. This is not sanitization. "jpeg",
// "png" and "webp" re-encode pixels without metadata, also capped at 16 MiB.
// No EXIF orientation or color profile is applied. JPEG composites onto white.
// JPEG and lossy WebP take quality 1..100 (0 defaults to 85); PNG ignores it.
func Process(data []byte, format string, quality int) (result Result, err error) {
	// Treat codec panics on malformed input as errors; memory and work limits
	// must still be enforced before invoking the codecs.
	defer func() {
		if recover() != nil {
			result, err = Result{}, errInvalid
		}
	}()
	if len(data) > maxBytes {
		return Result{}, ErrLimit
	}
	switch format {
	case "", "original", "png":
	case "jpeg", "webp":
		if quality == 0 {
			quality = 85
		}
		if quality < 1 || quality > 100 {
			return Result{}, errors.New("media: quality must be between 1 and 100")
		}
	default:
		return Result{}, errors.New("media: unsupported output format")
	}

	original := format == "" || format == "original"
	img, ext, err := decode(data, original)
	if err != nil {
		return Result{}, fmt.Errorf("media: decode: %w", err)
	}
	if !original {
		var out limitedBuffer
		ext = format
		switch format {
		case "jpeg":
			ext = "jpg"
			img = flatten(img)
			err = jpeg.Encode(&out, img, &jpeg.Options{Quality: quality})
		case "png":
			err = png.Encode(&out, img)
		case "webp":
			err = webpenc.Encode(&out, img, webpenc.Options{Quality: quality, Method: 2})
		}
		if err != nil {
			return Result{}, fmt.Errorf("media: encode: %w", err)
		}
		data = out.buf.Bytes()
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	thumb, err := thumbnail(img, w, h)
	if err != nil {
		return Result{}, fmt.Errorf("media: thumbnail: %w", err)
	}
	return Result{Data: data, Thumb: thumb, Ext: ext, Width: w, Height: h}, nil
}

type limitedBuffer struct{ buf bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > maxBytes-b.buf.Len() {
		return 0, ErrLimit
	}
	return b.buf.Write(p)
}

func checkSize(w, h int) error {
	if w <= 0 || h <= 0 {
		return errInvalid
	}
	if w > maxDimension || h > maxDimension || w*h > maxPixels {
		return ErrLimit
	}
	return nil
}

// Use explicit codecs, not image.Decode: the WebP encoder also registers a
// decoder, and a generic decoder may allocate all animation frames at once.
func decode(data []byte, original bool) (image.Image, string, error) {
	var config func(io.Reader) (image.Config, error)
	var decodePixels func(io.Reader) (image.Image, error)
	var ext string
	switch {
	case bytes.HasPrefix(data, []byte("\xff\xd8")):
		// Bound repeated progressive scans. This conservative count includes
		// marker-like bytes in metadata as well as actual Start Of Scan markers.
		if bytes.Count(data, []byte{0xff, 0xda}) > 64 {
			return nil, "", ErrLimit
		}
		ext, config, decodePixels = "jpg", jpeg.DecodeConfig, jpeg.Decode
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		// image/png would silently decode only the fallback image of an APNG.
		for chunks := data[8:]; len(chunks) >= 12; {
			n := int(binary.BigEndian.Uint32(chunks))
			if n < 0 || n > len(chunks)-12 {
				return nil, "", errInvalid
			}
			switch string(chunks[4:8]) {
			case "acTL", "fcTL", "fdAT":
				return nil, "", errors.New("media: animated PNG is unsupported")
			case "IEND":
				chunks = nil
			default:
				chunks = chunks[12+n:]
			}
		}
		ext, config, decodePixels = "png", png.DecodeConfig, png.Decode
	case bytes.HasPrefix(data, []byte("BM")):
		ext, config, decodePixels = "bmp", bmp.DecodeConfig, bmp.Decode
	case bytes.HasPrefix(data, []byte("GIF")):
		img, err := decodeGIF(data, original)
		return img, "gif", err
	case bytes.HasPrefix(data, []byte("RIFF")):
		img, err := decodeWebP(data, original)
		return img, "webp", err
	default:
		return nil, "", errors.New("media: unsupported image format")
	}
	cfg, err := config(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if err := checkSize(cfg.Width, cfg.Height); err != nil {
		return nil, "", err
	}
	img, err := decodePixels(bytes.NewReader(data))
	if err == nil && img.Bounds().Size() != image.Pt(cfg.Width, cfg.Height) {
		return nil, "", errInvalid
	}
	return img, ext, err
}

func flatten(src image.Image) image.Image {
	if m, ok := src.(interface{ Opaque() bool }); ok && m.Opaque() {
		return src
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	return dst
}

func thumbnail(src image.Image, w, h int) ([]byte, error) {
	if edge := max(w, h); edge > thumbEdge {
		w = max(1, (w*thumbEdge+edge/2)/edge)
		h = max(1, (h*thumbEdge+edge/2)/edge)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	// ApproxBiLinear needs no intermediate buffer proportional to source height.
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	var out bytes.Buffer
	err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 80})
	return out.Bytes(), err
}
