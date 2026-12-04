// Package pdfimg writes a one-page PDF around a JPEG picture, for saving the
// network map as a PDF (issue #49).
package pdfimg

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"image/jpeg"
)

// FromJPEG returns a PDF with one page of ptW × ptH points showing the
// picture over the whole page.
func FromJPEG(jpg []byte, ptW, ptH float64) ([]byte, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(jpg))
	if err != nil {
		return nil, fmt.Errorf("not a JPEG picture: %w", err)
	}
	if ptW <= 0 || ptH <= 0 || ptW > 14400 || ptH > 14400 {
		return nil, errors.New("page size out of range")
	}
	space := "DeviceRGB"
	if cfg.ColorModel == color.GrayModel {
		space = "DeviceGray"
	}
	var b bytes.Buffer
	var offs []int
	obj := func(body string) {
		offs = append(offs, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offs), body)
	}
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj("<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /XObject << /Im0 4 0 R >> >> /Contents 5 0 R >>", ptW, ptH))
	offs = append(offs, b.Len())
	fmt.Fprintf(&b, "4 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n", cfg.Width, cfg.Height, space, len(jpg))
	b.Write(jpg)
	b.WriteString("\nendstream\nendobj\n")
	content := fmt.Sprintf("q %.2f 0 0 %.2f 0 0 cm /Im0 Do Q", ptW, ptH)
	obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes(), nil
}
