package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProductImageExtension(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "JPEG", data: []byte{0xff, 0xd8, 0xff, 0xe0}, want: ".jpg"},
		{name: "PNG", data: []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, want: ".png"},
		{name: "WebP", data: []byte{'R', 'I', 'F', 'F', 0, 0, 0, 0, 'W', 'E', 'B', 'P'}, want: ".webp"},
		{name: "SVG is rejected", data: []byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>"), want: ""},
		{name: "truncated PNG is rejected", data: []byte{0x89, 'P', 'N', 'G'}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := productImageExtension(tt.data); got != tt.want {
				t.Fatalf("productImageExtension() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidProductImageURL(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "/api/uploads/product-images/0123456789abcdef0123456789abcdef.jpg", want: true},
		{value: "/uploads/product-images/0123456789abcdef0123456789abcdef.jpg", want: false},
		{value: "/api/uploads/product-images/../../secret.png", want: false},
		{value: "https://example.test/image.png", want: false},
		{value: "/api/uploads/product-images/0123456789abcdef0123456789abcdef.svg", want: false},
	}
	for _, tt := range tests {
		if got := validProductImageURL(tt.value); got != tt.want {
			t.Errorf("validProductImageURL(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestValidateProductImageSizeAndFormat(t *testing.T) {
	valid := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	if extension, err := validateProductImage(valid); err != nil || extension != ".png" {
		t.Fatalf("valid PNG = (%q, %v), want .png and no error", extension, err)
	}
	if _, err := validateProductImage([]byte("GIF89a")); err == nil {
		t.Fatal("unsupported image format was accepted")
	}
	tooLarge := make([]byte, productImageMaxBytes+1)
	copy(tooLarge, valid)
	if _, err := validateProductImage(tooLarge); err == nil {
		t.Fatal("image over 5 MB was accepted")
	}
}

func TestUploadedProductImageIsScopedToTenant(t *testing.T) {
	directory := t.TempDir()
	name := "0123456789abcdef0123456789abcdef.png"
	path := filepath.Join(directory, "tenant-a", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, 0o600); err != nil {
		t.Fatal(err)
	}
	imageURL := "/api/uploads/product-images/" + name
	if err := validateUploadedProductImage(directory, "tenant-a", imageURL); err != nil {
		t.Fatalf("tenant should be able to use its image: %v", err)
	}
	if err := validateUploadedProductImage(directory, "tenant-b", imageURL); err == nil {
		t.Fatal("image from another tenant was accepted")
	}
}
