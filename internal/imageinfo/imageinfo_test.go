package imageinfo

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestIsImage(t *testing.T) {
	for name, want := range map[string]bool{
		"a.jpg": true, "a.JPEG": true, "a.png": true, "a.webp": true,
		"a.tif": true, "a.TIFF": true, "a.pdf": false, "a.txt": false, "tif": false,
	} {
		if got := IsImage(name); got != want {
			t.Errorf("IsImage(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestIsTIFF(t *testing.T) {
	for name, want := range map[string]bool{
		"a.tif": true, "a.Tiff": true, "a.png": false, "a.tif.png": false,
	} {
		if got := IsTIFF(name); got != want {
			t.Errorf("IsTIFF(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestScanDirectoryListsTIFFWithoutDecoding(t *testing.T) {
	dir := t.TempDir()

	f, err := os.Create(filepath.Join(dir, "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewGray(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	f.Close()

	// not a real TIFF: must be listed anyway, since TIFFs are not decoded
	if err := os.WriteFile(filepath.Join(dir, "b.tif"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "c.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	images, err := ScanDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 2 {
		t.Fatalf("got %d images, want 2", len(images))
	}
	if images[0].Width != 3 || images[0].Height != 2 {
		t.Errorf("png size = %dx%d, want 3x2", images[0].Width, images[0].Height)
	}
	if filepath.Base(images[1].Path) != "b.tif" || images[1].Format != "image/tiff" {
		t.Errorf("tiff entry = %+v", images[1])
	}
}
