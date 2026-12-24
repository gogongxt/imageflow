package media

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/gif"
	"io"

	"golang.org/x/image/webp"
)

// Charge a full canvas per frame, including frames which only update a tile.
// Each frame is decoded independently for validation; retain only the first.
type animation struct {
	canvas image.Rectangle
	frames int
	first  image.Image
}

func (a *animation) addFrame(rect image.Rectangle, original bool) error {
	if rect.Empty() || !rect.In(a.canvas) {
		return errInvalid
	}
	a.frames++
	if !original && a.frames > 1 {
		return ErrAnimated
	}
	if a.frames > maxFrames || a.frames > maxAnimationPixels/(a.canvas.Dx()*a.canvas.Dy()) {
		return ErrLimit
	}
	return nil
}

// A frame may be smaller than the logical screen. Preserve its placement on
// a transparent canvas, rather than cropping or stretching it to fill the preview.
func (a *animation) saveFirst(img image.Image, rect image.Rectangle) {
	if rect == a.canvas {
		a.first = img
		return
	}
	dst := image.NewNRGBA(a.canvas)
	draw.Draw(dst, rect, img, img.Bounds().Min, draw.Src)
	a.first = dst
}

func decodeGIF(data []byte, original bool) (image.Image, error) {
	cfg, err := gif.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err := checkSize(cfg.Width, cfg.Height); err != nil {
		return nil, err
	}
	a := animation{canvas: image.Rect(0, 0, cfg.Width, cfg.Height)}
	// Each image descriptor reuses the logical screen and global palette.
	header := data[:13+paletteBytes(data[10])]
	start := len(header)
	for pos := start; pos < len(data); {
		kind := data[pos]
		var rect image.Rectangle
		switch kind {
		case 0x3b: // trailer
			if a.first == nil || pos+1 != len(data) {
				return nil, errInvalid
			}
			return a.first, nil
		case 0x21: // extension introducer and label
			pos += 2
		case 0x2c: // image descriptor, optional local palette, LZW code size
			if len(data)-pos < 10 {
				return nil, errInvalid
			}
			d := data[pos+1:]
			u16 := binary.LittleEndian.Uint16
			x, y := int(u16(d)), int(u16(d[2:]))
			rect = image.Rect(x, y, x+int(u16(d[4:])), y+int(u16(d[6:])))
			if err := a.addFrame(rect, original); err != nil {
				return nil, err
			}
			pos += 11 + paletteBytes(d[8])
		default:
			return nil, errInvalid
		}
		// Extensions and image data both end with a zero-length sub-block.
		for {
			if pos >= len(data) {
				return nil, errInvalid
			}
			n := int(data[pos])
			pos += n + 1
			if n == 0 {
				break
			}
		}
		if kind == 0x2c {
			img, err := gif.Decode(io.MultiReader(bytes.NewReader(header), bytes.NewReader(data[start:pos])))
			if err != nil {
				return nil, err
			}
			if img.Bounds() != rect {
				return nil, errInvalid
			}
			if a.frames == 1 {
				a.saveFirst(img, rect)
			}
			start = pos
		}
	}
	return nil, errInvalid
}

func paletteBytes(flags byte) int {
	if flags&0x80 == 0 {
		return 0
	}
	return 3 << (1 + (flags & 7))
}

func decodeWebP(data []byte, original bool) (image.Image, error) {
	if len(data) < 20 || int(binary.LittleEndian.Uint32(data[4:])) != len(data)-8 || string(data[8:12]) != "WEBP" {
		return nil, errInvalid
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err := checkSize(cfg.Width, cfg.Height); err != nil {
		return nil, err
	}
	a := animation{canvas: image.Rect(0, 0, cfg.Width, cfg.Height)}
	var animated, seenANIM, still bool
	for pos := 12; pos < len(data); {
		if len(data)-pos < 8 {
			return nil, errInvalid
		}
		n := int(binary.LittleEndian.Uint32(data[pos+4:]))
		if n < 0 || n > len(data)-pos-8 {
			return nil, errInvalid
		}
		chunk := data[pos+8 : pos+8+n]
		switch string(data[pos : pos+4]) {
		case "VP8X":
			if pos != 12 || n != 10 {
				return nil, errInvalid
			}
			animated = chunk[0]&2 != 0
			if animated && !original {
				return nil, ErrAnimated
			}
		case "ANIM":
			if !animated || seenANIM || n != 6 {
				return nil, errInvalid
			}
			seenANIM = true
		case "ANMF":
			if !seenANIM || n < 24 {
				return nil, errInvalid
			}
			if err := a.decodeWebPFrame(chunk); err != nil {
				return nil, err
			}
		case "VP8 ", "VP8L":
			if animated || still {
				return nil, errInvalid
			}
			still = true
		case "ALPH":
			if animated || still {
				return nil, errInvalid
			}
		}
		pos += 8 + n + n%2 // RIFF chunks are padded to even length.
		if pos > len(data) {
			return nil, errInvalid
		}
	}
	if animated && a.first != nil {
		return a.first, nil
	}
	if !still {
		return nil, errInvalid
	}
	return webp.Decode(bytes.NewReader(data))
}

func u24(p []byte) int {
	return int(p[0]) | int(p[1])<<8 | int(p[2])<<16
}

func (a *animation) decodeWebPFrame(frame []byte) error {
	x, y := 2*u24(frame), 2*u24(frame[3:])
	w, h := 1+u24(frame[6:]), 1+u24(frame[9:])
	rect := image.Rect(x, y, x+w, y+h)
	if err := a.addFrame(rect, true); err != nil {
		return err
	}
	// ANMF carries WebP image subchunks. Wrap them with a fresh VP8X
	// header so x/image/webp checks the inner VP8/VP8L size against the
	// bounded frame dimensions *before* decoding pixels (including ALPH).
	payload := frame[16:]
	var header [30]byte
	copy(header[:], "RIFF....WEBPVP8X\x0a")
	binary.LittleEndian.PutUint32(header[4:], uint32(len(header)-8+len(payload)))
	if string(payload[:4]) == "ALPH" {
		header[20] = 0x10
	}
	copy(header[24:], frame[6:12])
	img, err := webp.Decode(io.MultiReader(bytes.NewReader(header[:]), bytes.NewReader(payload)))
	if err != nil {
		return err
	}
	if a.frames == 1 {
		a.saveFirst(img, rect)
	}
	return nil
}
