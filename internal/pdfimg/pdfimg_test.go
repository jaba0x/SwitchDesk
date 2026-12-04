package pdfimg

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"regexp"
	"strconv"
	"testing"
)

func TestFromJPEG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	img.Set(3, 3, color.RGBA{255, 0, 0, 255})
	var j bytes.Buffer
	if err := jpeg.Encode(&j, img, nil); err != nil {
		t.Fatal(err)
	}
	pdf, err := FromJPEG(j.Bytes(), 400, 200)
	if err != nil {
		t.Fatal(err)
	}
	s := string(pdf)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.HasSuffix(pdf, []byte("%%EOF\n")) || !bytes.Contains(pdf, []byte("/Width 40 /Height 20 /ColorSpace /DeviceRGB")) {
		t.Fatalf("pdf:\n%s", s[:200])
	}
	// every xref offset points at its object
	m := regexp.MustCompile(`(\d{10}) 00000 n`).FindAllStringSubmatch(s, -1)
	if len(m) != 5 {
		t.Fatalf("%d xref entries", len(m))
	}
	for i, x := range m {
		off, _ := strconv.Atoi(x[1])
		if want := strconv.Itoa(i+1) + " 0 obj"; s[off:off+len(want)] != want {
			t.Fatalf("object %d at %d: %q", i+1, off, s[off:off+10])
		}
	}
	sx := regexp.MustCompile(`startxref\n(\d+)`).FindStringSubmatch(s)
	if off, _ := strconv.Atoi(sx[1]); s[off:off+4] != "xref" {
		t.Fatal("startxref")
	}
	if _, err := FromJPEG([]byte("nope"), 10, 10); err == nil {
		t.Fatal("accepted junk")
	}
}
