package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken  = errors.New("invalid token")
	ErrExpiredToken  = errors.New("token has expired")
	ErrInvalidTenant = errors.New("invalid tenant in token")
	ErrMissingClaims = errors.New("missing required claims")
)

// JWTClaims représente les claims d'un JWT contextualisé
type JWTClaims struct {
	UserID   string `json:"sub"` // Subject (ID utilisateur)
	Email    string `json:"email"`
	FullName string `json:"full_name"`

	// Contexte tenant
	TenantID   string `json:"tenant_id"` // Tenant actif
	TenantName string `json:"tenant_name"`

	// Rôle et permissions dans ce tenant
	RoleID    string `json:"role_id"`
	RoleName  string `json:"role_name"`
	RoleLevel int    `json:"role_level"`

	// Scope
	ScopeType string `json:"scope_type,omitempty"` // SERVICE, POLE, HOSPITAL
	ScopeID   string `json:"scope_id,omitempty"`
	ScopeName string `json:"scope_name,omitempty"`

	// Permissions (codes)
	Permissions []string `json:"permissions"`

	// Sécurité
	MFAVerified bool `json:"mfa_verified"`
	IsEmergency bool `json:"is_emergency,omitempty"`

	// Métadonnées
	SessionID string `json:"session_id"`
	IPAddress string `json:"ip_address,omitempty"`

	// Claims JWT standards
	jwt.RegisteredClaims
}

// JWTManager gère la création et validation des JWT
type JWTManager struct {
	secretKey       string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	issuer          string
}

// NewJWTManager crée un nouveau gestionnaire JWT
func NewJWTManager(secretKey string, accessTTL, refreshTTL time.Duration, issuer string) *JWTManager {
	return &JWTManager{
		secretKey:       secretKey,
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
		issuer:          issuer,
	}
}

// GenerateAccessToken génère un JWT access token
func (m *JWTManager) GenerateAccessToken(claims *JWTClaims) (string, error) {
	now := time.Now()

	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(m.accessTokenTTL))
	claims.Issuer = m.issuer
	claims.NotBefore = jwt.NewNumericDate(now)

	// Générer un session ID unique si non fourni
	if claims.SessionID == "" {
		claims.SessionID = GenerateUUID()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// GenerateRefreshToken génère un refresh token (avec moins de claims)
func (m *JWTManager) GenerateRefreshToken(userID, tenantID, sessionID string) (string, error) {
	now := time.Now()

	claims := &jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    m.issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.refreshTokenTTL)),
		NotBefore: jwt.NewNumericDate(now),
		ID:        sessionID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// ValidateToken valide et parse un JWT
func (m *JWTManager) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Vérifier la méthode de signature
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(m.secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Validation des claims requis
	if claims.UserID == "" || claims.TenantID == "" || claims.RoleID == "" {
		return nil, ErrMissingClaims
	}

	return claims, nil
}

// ValidateRefreshToken valide un refresh token
func (m *JWTManager) ValidateRefreshToken(tokenString string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(m.secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// HasPermission vérifie si le token a une permission spécifique
func (c *JWTClaims) HasPermission(permission string) bool {
	for _, p := range c.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// HasAnyPermission vérifie si le token a au moins une des permissions
func (c *JWTClaims) HasAnyPermission(permissions ...string) bool {
	for _, required := range permissions {
		if c.HasPermission(required) {
			return true
		}
	}
	return false
}

// HasAllPermissions vérifie si le token a toutes les permissions
func (c *JWTClaims) HasAllPermissions(permissions ...string) bool {
	for _, required := range permissions {
		if !c.HasPermission(required) {
			return false
		}
	}
	return true
}

// IsForTenant vérifie si le token est pour un tenant spécifique
func (c *JWTClaims) IsForTenant(tenantID string) bool {
	return c.TenantID == tenantID
}

// RequiresMFA vérifie si le token nécessite MFA
func (c *JWTClaims) RequiresMFA() bool {
	return !c.MFAVerified
}

// TokenPair représente une paire access + refresh token
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// GenerateTokenPair génère une paire de tokens
func (m *JWTManager) GenerateTokenPair(claims *JWTClaims) (*TokenPair, error) {
	accessToken, err := m.GenerateAccessToken(claims)
	if err != nil {
		return nil, err
	}

	refreshToken, err := m.GenerateRefreshToken(claims.UserID, claims.TenantID, claims.SessionID)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(m.accessTokenTTL.Seconds()),
		ExpiresAt:    time.Now().Add(m.accessTokenTTL),
	}, nil
}
