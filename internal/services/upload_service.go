package services

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fede-quinteros/learning-go-shop/internal/interfaces"
	"github.com/google/uuid"
)

type UploadService struct {
	provider interfaces.UploadProvider
}

func NewUploadService(provider interfaces.UploadProvider) *UploadService {
	return &UploadService{
		provider: provider,
	}
}

func (s *UploadService) UploadProductImage(productID uint, file *multipart.FileHeader) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !isValidImageExtension(ext) {
		return "", fmt.Errorf("invalid image extension: %s", ext)
	}

	newFilName := uuid.New().String() + ext

	path := fmt.Sprintf("products/%d/%s%s", productID, newFilName, ext)

	return s.provider.UploadFile(file, path)
}

func isValidImageExtension(ext string) bool {
	validExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	return slices.Contains(validExtensions, ext)
}
