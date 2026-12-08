package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func writeZip(t *testing.T, path string, files map[string]string, link [2]string) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	// the link first, so a later file could try to go through it
	if link[0] != "" {
		h := &zip.FileHeader{Name: link[0]}
		h.SetMode(os.ModeSymlink | 0o777)
		fw, _ := w.CreateHeader(h)
		fw.Write([]byte(link[1]))
	}
	for name, body := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0o755)
		fw, _ := w.CreateHeader(h)
		fw.Write([]byte(body))
	}
	w.Close()
	f.Close()
}

// The update zip is unpacked with its modes and links, and nothing may land
// outside the folder it's unpacked into.
func TestUnzipUpdate(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.zip")
	writeZip(t, good, map[string]string{"SwitchDesk.app/Contents/MacOS/SwitchDesk": "bin", "SwitchDesk.app/Contents/Info.plist": "plist"},
		[2]string{"SwitchDesk.app/Contents/Current", "MacOS"})
	out := filepath.Join(dir, "out")
	if err := unzip(good, out); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(out, "SwitchDesk.app/Contents/MacOS/SwitchDesk"))
	if err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Fatalf("binary: %v %v", fi, err)
	}
	if l, err := os.Readlink(filepath.Join(out, "SwitchDesk.app/Contents/Current")); err != nil || l != "MacOS" {
		t.Fatalf("link: %q %v", l, err)
	}
	cp := filepath.Join(dir, "copy.app")
	if err := copyTree(filepath.Join(out, "SwitchDesk.app"), cp); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(cp, "Contents/MacOS/SwitchDesk")); string(b) != "bin" {
		t.Fatal("copy")
	}
	for _, bad := range []struct {
		files map[string]string
		link  [2]string
	}{
		{map[string]string{"../evil": "x"}, [2]string{}},
		{map[string]string{"a/../../evil": "x"}, [2]string{}},
		{map[string]string{`a\..\evil`: "x"}, [2]string{}},
		{map[string]string{"/tmp/evil": "x"}, [2]string{}},
		{nil, [2]string{"SwitchDesk.app/l", "/etc"}},
		{nil, [2]string{"SwitchDesk.app/l", "../../.."}},
		{nil, [2]string{"SwitchDesk.app/l", "a/../b"}},
		// a link, then a file written through it
		{map[string]string{"SwitchDesk.app/l/evil": "x"}, [2]string{"SwitchDesk.app/l", "Contents"}},
	} {
		z := filepath.Join(dir, "bad.zip")
		writeZip(t, z, bad.files, bad.link)
		if err := unzip(z, filepath.Join(dir, "badout")); err == nil {
			t.Errorf("unpacked %v %v", bad.files, bad.link)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "evil")); err == nil {
		t.Fatal("wrote outside")
	}
}
