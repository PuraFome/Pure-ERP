package catalog

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PuraFome/Pure-ERP/internal/auth"
)

const productImageMaxBytes = 5 << 20

var productImageNamePattern = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|webp)$`)

type imageUploadResponse struct {
	ImageURL string `json:"imageUrl"`
}

func productImageExtension(data []byte) string {
	switch {
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		return ".jpg"
	case len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n":
		return ".png"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return ".webp"
	default:
		return ""
	}
}

func validProductImageURL(value string) bool {
	const prefix = "/api/uploads/product-images/"
	if !strings.HasPrefix(value, prefix) {
		return false
	}
	name := strings.TrimPrefix(value, prefix)
	return productImageNamePattern.MatchString(name)
}

func validateProductImage(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("imagem vazia")
	}
	if len(data) > productImageMaxBytes {
		return "", errors.New("imagem maior que 5 MB")
	}
	extension := productImageExtension(data)
	if extension == "" {
		return "", errors.New("use uma imagem JPG, PNG ou WebP")
	}
	return extension, nil
}

func validateUploadedProductImage(directory string, tenantID string, imageURL string) error {
	if imageURL == "" {
		return nil
	}
	if !validProductImageURL(imageURL) {
		return errors.New("imagem de produto inválida")
	}
	name := strings.TrimPrefix(imageURL, "/api/uploads/product-images/")
	file, err := os.Open(filepath.Join(directory, tenantID, name))
	if err != nil {
		return errors.New("imagem de produto não encontrada")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > productImageMaxBytes || info.Size() == 0 {
		return errors.New("imagem de produto inválida")
	}
	header := make([]byte, 12)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return errors.New("imagem de produto inválida")
	}
	if productImageExtension(header[:n]) != filepath.Ext(name) {
		return errors.New("imagem de produto inválida")
	}
	return nil
}

func (s *Service) UploadProductImage(w http.ResponseWriter, r *http.Request) {
	principal, err := s.identity.Authenticate(r.Context(), r.Header)
	if err != nil || !canManageCatalog(principal) {
		http.Error(w, "perfil sem permissão para esta operação", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, productImageMaxBytes+(1<<20))
	if err := r.ParseMultipartForm(productImageMaxBytes); err != nil {
		http.Error(w, "arquivo inválido ou maior que 5 MB", http.StatusRequestEntityTooLarge)
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "selecione uma imagem", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > productImageMaxBytes {
		http.Error(w, "imagem maior que 5 MB", http.StatusRequestEntityTooLarge)
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, productImageMaxBytes+1))
	if err != nil || len(data) == 0 || len(data) > productImageMaxBytes {
		http.Error(w, "arquivo inválido ou maior que 5 MB", http.StatusBadRequest)
		return
	}
	extension, err := validateProductImage(data)
	if err != nil {
		status := http.StatusUnsupportedMediaType
		if len(data) > productImageMaxBytes {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(w, err.Error(), status)
		return
	}
	var randomID [16]byte
	if _, err := rand.Read(randomID[:]); err != nil {
		http.Error(w, "não foi possível salvar a imagem", http.StatusInternalServerError)
		return
	}
	name := hex.EncodeToString(randomID[:]) + extension
	directory := filepath.Join(s.imageDir, string(principal.TenantID))
	if err := os.MkdirAll(directory, 0o700); err != nil {
		http.Error(w, "não foi possível salvar a imagem", http.StatusInternalServerError)
		return
	}
	if err := os.WriteFile(filepath.Join(directory, name), data, 0o600); err != nil {
		http.Error(w, "não foi possível salvar a imagem", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(imageUploadResponse{ImageURL: "/api/uploads/product-images/" + name})
}

func (s *Service) ServeProductImage(w http.ResponseWriter, r *http.Request) {
	principal, err := s.identity.Authenticate(r.Context(), r.Header)
	if err != nil {
		http.Error(w, "sessão inválida", http.StatusUnauthorized)
		return
	}
	name := r.PathValue("filename")
	if !productImageNamePattern.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.imageDir, string(principal.TenantID), name)
	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	contentType := map[string]string{".jpg": "image/jpeg", ".png": "image/png", ".webp": "image/webp"}[filepath.Ext(name)]
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	http.ServeContent(w, r, name, info.ModTime(), file)
}

func canManageCatalog(principal auth.Principal) bool {
	return principal.HasRole("admin") || principal.HasRole("stock")
}
