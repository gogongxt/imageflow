package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	webpenc "github.com/gen2brain/webp"
	"golang.org/x/image/webp"
)

func sample(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.SetNRGBA(x, y, color.NRGBA{uint8(x * 13), uint8(y * 5), 75, 255})
		}
	}
	return m
}

func encode(t testing.TB, img image.Image, ext string) []byte {
	t.Helper()
	var b bytes.Buffer
	var err error
	switch ext {
	case "jpg":
		err = jpeg.Encode(&b, img, nil)
	case "png":
		err = png.Encode(&b, img)
	case "gif":
		err = gif.Encode(&b, img, nil)
	case "webp":
		err = webpenc.Encode(&b, img, webpenc.Options{Lossless: true})
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func check(t *testing.T, data []byte, format, ext string, w, h, tw, th int) Result {
	t.Helper()
	before := bytes.Clone(data)
	r, err := Process(data, format, 82)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, data) || ((format == "" || format == "original") && !bytes.Equal(before, r.Data)) {
		t.Fatal("input or original changed")
	}
	if r.Width != w || r.Height != h || r.Ext != ext {
		t.Fatalf("got %dx%d .%s, want %dx%d .%s", r.Width, r.Height, r.Ext, w, h, ext)
	}
	thumb, err := jpeg.Decode(bytes.NewReader(r.Thumb))
	if err != nil || thumb.Bounds().Size() != image.Pt(tw, th) {
		t.Fatalf("bad thumbnail, want %dx%d: %v", tw, th, err)
	}
	return r
}

func TestStatic(t *testing.T) {
	for _, src := range []string{"jpg", "png", "gif", "webp"} {
		t.Run(src, func(t *testing.T) {
			data := encode(t, sample(33, 18), src)
			check(t, data, "", src, 33, 18, 33, 18)
			check(t, data, "original", src, 33, 18, 33, 18)
			for _, format := range []string{"jpeg", "png", "webp"} {
				ext := format
				if ext == "jpeg" {
					ext = "jpg"
				}
				r := check(t, data, format, ext, 33, 18, 33, 18)
				check(t, r.Data, "original", ext, 33, 18, 33, 18)
			}
		})
	}
}

func TestThumbnail(t *testing.T) {
	for _, s := range [][4]int{{960, 600, 480, 300}, {240, 960, 120, 480}, {1, 12000, 1, 480}} {
		check(t, encode(t, sample(s[0], s[1]), "png"), "", "png", s[0], s[1], s[2], s[3])
	}
}

func TestTransparencyAndQuality(t *testing.T) {
	m := sample(64, 64)
	for y := range 24 {
		for x := range 24 {
			m.SetNRGBA(x, y, color.NRGBA{})
		}
	}
	data := encode(t, m, "png")
	for _, format := range []string{"jpeg", "webp"} {
		lo, err := Process(data, format, 1)
		if err != nil {
			t.Fatal(err)
		}
		hi, err := Process(data, format, 100)
		if err != nil || bytes.Equal(lo.Data, hi.Data) {
			t.Fatalf("%s quality: %v", format, err)
		}
		if format == "webp" {
			img, err := webp.Decode(bytes.NewReader(hi.Data))
			if err != nil {
				t.Fatal(err)
			}
			if _, _, _, a := img.At(3, 3).RGBA(); a != 0 {
				t.Fatal("WebP lost transparency")
			}
			check(t, hi.Data, "original", "webp", 64, 64, 64, 64)
		} else {
			for _, b := range [][]byte{hi.Data, hi.Thumb} {
				img, err := jpeg.Decode(bytes.NewReader(b))
				if err != nil {
					t.Fatal(err)
				}
				if r, g, b, _ := img.At(3, 3).RGBA(); min(r, g, b) < 0xf000 {
					t.Fatal("JPEG transparency not flattened onto white")
				}
			}
		}
	}
}

func animatedGIF(t testing.TB, count int) []byte {
	t.Helper()
	var b bytes.Buffer
	g := gif.GIF{Config: image.Config{Width: 40, Height: 20}}
	for i := range count {
		frame := image.NewPaletted(image.Rect(16, 0, 40, 20), color.Palette{color.Black, color.White})
		frame.SetColorIndex(20, 10, uint8(i%2))
		g.Image = append(g.Image, frame)
		g.Delay = append(g.Delay, 2)
	}
	if err := gif.EncodeAll(&b, &g); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func animatedWebP(t testing.TB) []byte {
	t.Helper()
	var b bytes.Buffer
	anim := &webpenc.WEBP{Image: []image.Image{sample(40, 20), image.NewNRGBA(image.Rect(0, 0, 40, 20))}, Delay: []int{100, 100}}
	if err := webpenc.EncodeAll(&b, anim); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte("ANMF")) {
		t.Fatal("missing animation")
	}
	return b.Bytes()
}

func TestAnimation(t *testing.T) {
	for ext, data := range map[string][]byte{"gif": animatedGIF(t, 2), "webp": animatedWebP(t)} {
		t.Run(ext, func(t *testing.T) {
			r := check(t, data, "original", ext, 40, 20, 40, 20)
			if ext == "gif" {
				thumb, _ := jpeg.Decode(bytes.NewReader(r.Thumb))
				left, _, _, _ := thumb.At(3, 3).RGBA()
				right, _, _, _ := thumb.At(30, 3).RGBA()
				if left < 0xf000 || right > 0x1000 {
					t.Fatal("offset frame not positioned on canvas")
				}
			}
			for _, format := range []string{"jpeg", "png", "webp"} {
				if _, err := Process(data, format, 80); !errors.Is(err, ErrAnimated) {
					t.Fatalf("%s: got %v, want ErrAnimated", format, err)
				}
			}
			if _, err := Process(data[:len(data)-1], "original", 0); err == nil {
				t.Fatal("accepted incomplete animation")
			}
		})
	}
}

func TestLimits(t *testing.T) {
	wideJPEG := encode(t, sample(1, 1), "jpg")
	sof := bytes.Index(wideJPEG, []byte{0xff, 0xc0})
	binary.BigEndian.PutUint16(wideJPEG[sof+7:], maxDimension+1)
	if _, err := Process(wideJPEG, "original", 0); !errors.Is(err, ErrLimit) {
		t.Fatalf("expected JPEG dimension limit, got %v", err)
	}
	bigGIF := animatedGIF(t, 5)
	binary.LittleEndian.PutUint16(bigGIF[6:], 4000)
	binary.LittleEndian.PutUint16(bigGIF[8:], 4000)
	bigPNG := encode(t, sample(1, 1), "png")
	binary.BigEndian.PutUint32(bigPNG[16:], 5000)
	binary.BigEndian.PutUint32(bigPNG[20:], 5000)
	binary.BigEndian.PutUint32(bigPNG[29:], crc32.ChecksumIEEE(bigPNG[12:29]))
	wideWebP := animatedWebP(t)
	binary.LittleEndian.PutUint16(wideWebP[24:], maxDimension)
	for _, input := range [][]byte{bigGIF, animatedGIF(t, maxFrames+1), bigPNG, wideWebP, make([]byte, maxBytes+1)} {
		if _, err := Process(input, "", 0); !errors.Is(err, ErrLimit) {
			t.Errorf("%q: expected ErrLimit, got %v", input[:8], err)
		}
	}
}

func TestMetadata(t *testing.T) {
	jpg := encode(t, sample(12, 12), "jpg")
	// An APP1 segment with an EXIF signature and a recognizable marker.
	metadata := []byte("Exif\x00\x00private-location")
	data := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(metadata) + 2)}, metadata...)
	data = append(data, jpg[2:]...)
	check(t, data, "original", "jpg", 12, 12, 12, 12)
	r := check(t, data, "jpeg", "jpg", 12, 12, 12, 12)
	if bytes.Contains(r.Data, metadata) || bytes.Contains(r.Thumb, metadata) {
		t.Fatal("JPEG conversion retained original metadata")
	}
}

func TestBadLaterFrame(t *testing.T) {
	data := animatedWebP(t)
	// Change the last ANMF's width, leaving its VP8 payload untouched.
	last := bytes.LastIndex(data, []byte("ANMF"))
	data[last+8+6] ^= 1
	if _, err := Process(data, "original", 0); err == nil {
		t.Fatal("accepted inconsistent WebP frame dimensions")
	}
	data = animatedGIF(t, 2)
	// A non-existent LZW code size in the last frame must not be ignored.
	last = bytes.LastIndex(data, []byte{0x2c, 16, 0, 0, 0, 24, 0, 20, 0})
	data[last+10+paletteBytes(data[last+9])] = 0
	if _, err := Process(data, "original", 0); err == nil {
		t.Fatal("accepted broken GIF frame data")
	}
}

func FuzzDecode(f *testing.F) {
	for _, ext := range []string{"jpg", "png", "gif", "webp"} {
		f.Add(encode(f, sample(4, 3), ext))
	}
	f.Add(animatedGIF(f, 2))
	f.Add(animatedWebP(f))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > maxBytes {
			return
		}
		// Exercise parsers directly so Process's panic guard can't hide bugs.
		img, _, err := decode(data, true)
		if err == nil && checkSize(img.Bounds().Dx(), img.Bounds().Dy()) != nil {
			t.Fatal("decoded image outside dimensions limit")
		}
	})
}

func TestAPNG(t *testing.T) {
	static := encode(t, sample(10, 10), "png")
	control := []byte("\x00\x00\x00\x08acTL\x00\x00\x00\x02\x00\x00\x00\x00")
	control = binary.BigEndian.AppendUint32(control, crc32.ChecksumIEEE(control[4:]))
	data := bytes.Join([][]byte{static[:33], control, static[33:]}, nil)
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	if _, err := Process(data, "jpeg", 90); err == nil {
		t.Fatal("silently flattened APNG")
	}
}

func TestInvalid(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("<svg>"), []byte("GIF89a"), []byte("RIFF"), []byte("\xff\xd8"), []byte("\x89PNG\r\n\x1a\n")} {
		if _, err := Process(data, "", 0); err == nil {
			t.Fatalf("accepted %q", data)
		}
	}
	data := encode(t, sample(10, 10), "png")
	if _, err := Process(data, "bmp", 0); err == nil {
		t.Fatal("accepted unsupported output format")
	}
	if _, err := Process(data, "jpeg", 101); err == nil {
		t.Fatal("accepted invalid quality")
	}
}
