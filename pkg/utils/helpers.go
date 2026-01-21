package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// GenerateUUID génère un UUID v4
func GenerateUUID() string {
	return uuid.New().String()
}

// HashPassword hash un mot de passe avec bcrypt
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// VerifyPassword vérifie un mot de passe
func VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GenerateRandomString génère une chaîne aléatoire de n bytes
func GenerateRandomString(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GenerateSessionID génère un ID de session unique
func GenerateSessionID() string {
	return "sess_" + GenerateUUID()
}

// GenerateRequestID génère un ID de requête unique
func GenerateRequestID() string {
	return "req_" + GenerateUUID()
}

// Contains vérifie si une slice contient un élément
func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// Filter filtre une slice selon un prédicat
func Filter[T any](slice []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, item := range slice {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// Map transforme une slice
func Map[T any, U any](slice []T, transform func(T) U) []U {
	result := make([]U, len(slice))
	for i, item := range slice {
		result[i] = transform(item)
	}
	return result
}

// Unique retourne les éléments uniques d'une slice
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	result := make([]T, 0)

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}

// Chunk divise une slice en chunks de taille n
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return [][]T{slice}
	}

	chunks := make([][]T, 0)
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}

	return chunks
}

// StringPtr retourne un pointeur vers une string
func StringPtr(s string) *string {
	return &s
}

// IntPtr retourne un pointeur vers un int
func IntPtr(i int) *int {
	return &i
}

// BoolPtr retourne un pointeur vers un bool
func BoolPtr(b bool) *bool {
	return &b
}

// StringValue retourne la valeur d'un pointeur string ou une valeur par défaut
func StringValue(ptr *string, defaultValue string) string {
	if ptr == nil {
		return defaultValue
	}
	return *ptr
}

// Pagination helper
type PaginationParams struct {
	Page     int
	PageSize int
	SortBy   string
	SortDesc bool
}

// GetOffset calcule l'offset pour la pagination
func (p *PaginationParams) GetOffset() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	return (p.Page - 1) * p.PageSize
}

// GetLimit retourne la limite
func (p *PaginationParams) GetLimit() int {
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	return p.PageSize
}

// Validate valide les paramètres
func (p *PaginationParams) Validate() error {
	if p.Page < 0 {
		return fmt.Errorf("page must be >= 0")
	}
	if p.PageSize < 0 {
		return fmt.Errorf("page_size must be >= 0")
	}
	if p.PageSize > 100 {
		return fmt.Errorf("page_size must be <= 100")
	}
	return nil
}

// PaginatedResponse structure de réponse paginée
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

// NewPaginatedResponse crée une réponse paginée
func NewPaginatedResponse(data interface{}, page, pageSize int, total int64) *PaginatedResponse {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &PaginatedResponse{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}
