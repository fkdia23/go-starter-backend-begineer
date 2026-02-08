package service

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountLocked      = errors.New("account is locked")
	ErrAccountInactive    = errors.New("account is inactive")
	ErrEmailNotVerified   = errors.New("email not verified")
	ErrMFARequired        = errors.New("MFA verification required")
	ErrInvalidMFACode     = errors.New("invalid MFA code")
	ErrNoTenantAccess     = errors.New("user has no access to any tenant")
	ErrInvalidTenant      = errors.New("user doesn't have access to this tenant")
)

// AuthService gère l'authentification et l'autorisation
type AuthService struct {
	db         *gorm.DB
	jwtManager *utils.JWTManager
}

// NewAuthService crée un nouveau service d'authentification
func NewAuthService(db *gorm.DB, jwtManager *utils.JWTManager) *AuthService {
	return &AuthService{
		db:         db,
		jwtManager: jwtManager,
	}
}

// LoginRequest représente une demande de connexion
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	TenantID string `json:"tenant_id,omitempty"` // Optionnel: si l'utilisateur connaît déjà le tenant
}

// LoginResponse représente la réponse de connexion
type LoginResponse struct {
	RequiresTenantSelection bool             `json:"requires_tenant_selection,omitempty"`
	AvailableTenants        []TenantOption   `json:"available_tenants,omitempty"`
	RequiresMFA             bool             `json:"requires_mfa,omitempty"`
	MFAToken                string           `json:"mfa_token,omitempty"`
	Tokens                  *utils.TokenPair `json:"tokens,omitempty"`
	User                    *UserInfo        `json:"user,omitempty"`
}

// TenantOption représente un tenant disponible pour l'utilisateur
type TenantOption struct {
	TenantID   string `json:"tenant_id"`
	TenantName string `json:"tenant_name"`
	TenantCode string `json:"tenant_code"`
	RoleName   string `json:"role_name"`
}

// UserInfo représente les informations utilisateur dans la réponse
type UserInfo struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	FirstName   string   `json:"first_name"`
	LastName    string   `json:"last_name"`
	FullName    string   `json:"full_name"`
	TenantID    string   `json:"tenant_id"`
	TenantName  string   `json:"tenant_name"`
	RoleID      string   `json:"role_id"`
	RoleName    string   `json:"role_name"`
	RoleLevel   int      `json:"role_level"`
	Permissions []string `json:"permissions"`
}

// Login authentifie un utilisateur
func (s *AuthService) Login(req *LoginRequest, ipAddress string) (*LoginResponse, error) {
	// 1. Vérifier l'utilisateur
	var user models.User
	err := s.db.Where("email = ?", req.Email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// 2. Vérifier le statut du compte
	if user.IsLocked() {
		return nil, ErrAccountLocked
	}

	if !user.CanLogin() {
		if !user.EmailVerified {
			return nil, ErrEmailNotVerified
		}
		return nil, ErrAccountInactive
	}

	// 3. Vérifier le mot de passe
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		user.IncrementFailedAttempts()
		s.db.Save(&user)

		// Audit log
		s.createAuditLog(&user, "", models.AuditActionLoginFailed, "FAILED", ipAddress)

		return nil, ErrInvalidCredentials
	}

	// 4. Récupérer les tenants disponibles
	tenants, err := user.GetActiveTenants(s.db)
	if err != nil {
		return nil, err
	}

	if len(tenants) == 0 {
		return nil, ErrNoTenantAccess
	}

	// 5. Si tenant spécifié, valider et générer le token
	if req.TenantID != "" {
		return s.authenticateWithTenant(&user, req.TenantID, ipAddress)
	}

	// 6. Si un seul tenant, se connecter automatiquement
	if len(tenants) == 1 {
		return s.authenticateWithTenant(&user, tenants[0].ID, ipAddress)
	}

	// 7. Sinon, retourner la liste des tenants disponibles
	var tenantOptions []TenantOption

	for _, tenant := range tenants {
		var utr models.UserTenantRole
		err := s.db.Preload("Role").
			Where("user_id = ?", user.ID).
			Where("tenant_id = ?", tenant.ID).
			Where("is_active = ?", true).
			First(&utr).Error

		if err == nil {
			tenantOptions = append(tenantOptions, TenantOption{
				TenantID:   tenant.ID,
				TenantName: tenant.Name,
				TenantCode: tenant.Code,
				RoleName:   utr.Role.Name,
			})
		}
	}

	return &LoginResponse{
		RequiresTenantSelection: true,
		AvailableTenants:        tenantOptions,
	}, nil
}

// SelectTenant sélectionne un tenant et génère le JWT
func (s *AuthService) SelectTenant(email, tenantID, ipAddress string) (*LoginResponse, error) {
	// Récupérer l'utilisateur par email
	var user models.User
	err := s.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Vérifier que le compte est actif
	if !user.CanLogin() {
		if !user.EmailVerified {
			return nil, ErrEmailNotVerified
		}
		return nil, ErrAccountInactive
	}

	return s.authenticateWithTenant(&user, tenantID, ipAddress)
}

// authenticateWithTenant génère un JWT pour un utilisateur dans un tenant
func (s *AuthService) authenticateWithTenant(user *models.User, tenantID, ipAddress string) (*LoginResponse, error) {
	// 1. Vérifier l'accès au tenant
	hasAccess, err := user.HasAccessToTenant(s.db, tenantID)
	if err != nil {
		return nil, err
	}

	if !hasAccess {
		return nil, ErrInvalidTenant
	}

	// 2. Récupérer le UserTenantRole
	var utr models.UserTenantRole
	err = s.db.Preload("Role.Permissions").
		Preload("Tenant").
		Where("user_id = ?", user.ID).
		Where("tenant_id = ?", tenantID).
		Where("is_active = ?", true).
		First(&utr).Error

	if err != nil {
		return nil, err
	}

	// 3. Vérifier si MFA est requis (DÉSACTIVÉ - À implémenter plus tard)
	// TODO: Implémenter la vérification MFA avec TOTP
	// if user.MFAEnabled || utr.Role.RequireMFA {
	// 	// Générer un token temporaire MFA
	// 	return &LoginResponse{
	// 		RequiresMFA: true,
	// 		MFAToken:    "temp_mfa_token",
	// 	}, nil
	// }

	// 4. Générer le JWT
	permissions := make([]string, len(utr.Role.Permissions))
	for i, perm := range utr.Role.Permissions {
		permissions[i] = perm.Code
	}

	claims := &utils.JWTClaims{
		UserID:      user.ID,
		Email:       user.Email,
		FullName:    user.FullName(),
		TenantID:    utr.TenantID,
		TenantName:  utr.Tenant.Name,
		RoleID:      utr.RoleID,
		RoleName:    utr.Role.Name,
		RoleLevel:   int(utr.Role.Level),
		Permissions: permissions,
		MFAVerified: !user.MFAEnabled, // true si MFA pas activé
		IPAddress:   ipAddress,
	}

	// Si scope spécifique
	if utr.ScopeType != "" {
		claims.ScopeType = string(utr.ScopeType)
		if utr.ScopeID != nil {
			claims.ScopeID = *utr.ScopeID
		}
	}

	tokens, err := s.jwtManager.GenerateTokenPair(claims)
	if err != nil {
		return nil, err
	}

	// 5. Mettre à jour last_login
	user.UpdateLastLogin()
	s.db.Save(user)

	// 6. Créer un audit log
	s.createAuditLog(user, tenantID, models.AuditActionLogin, "SUCCESS", ipAddress)

	// 7. Retourner la réponse COMPLÈTE avec l'objet user
	return &LoginResponse{
		RequiresTenantSelection: false,
		RequiresMFA:             false,
		Tokens:                  tokens,
		User: &UserInfo{
			ID:          user.ID,
			Email:       user.Email,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			FullName:    user.FullName(),
			TenantID:    utr.TenantID,
			TenantName:  utr.Tenant.Name,
			RoleID:      utr.RoleID,
			RoleName:    utr.Role.Name,
			RoleLevel:   int(utr.Role.Level),
			Permissions: permissions,
		},
	}, nil
}

// VerifyMFA vérifie le code MFA et génère le JWT
func (s *AuthService) VerifyMFA(mfaToken, code, ipAddress string) (*LoginResponse, error) {
	// TODO: Implémenter la vérification TOTP
	// 1. Valider le mfaToken temporaire
	// 2. Vérifier le code TOTP
	// 3. Générer le JWT avec MFAVerified = true

	return nil, errors.New("not implemented")
}

// RefreshToken renouvelle un access token
func (s *AuthService) RefreshToken(refreshToken string) (*utils.TokenPair, error) {
	// 1. Valider le refresh token
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	// 2. Récupérer l'utilisateur
	userID := claims.Subject

	var user models.User
	err = s.db.First(&user, "id = ?", userID).Error
	if err != nil {
		return nil, err
	}

	if !user.CanLogin() {
		return nil, ErrAccountInactive
	}

	// 3. Récupérer le tenant actif de l'utilisateur
	tenants, err := user.GetActiveTenants(s.db)
	if err != nil || len(tenants) == 0 {
		return nil, ErrNoTenantAccess
	}

	// Utiliser le premier tenant actif
	// TODO: Récupérer le bon tenant depuis le session ID du refresh token
	tenantID := tenants[0].ID

	// 4. Récupérer le UserTenantRole
	var utr models.UserTenantRole
	err = s.db.Preload("Role.Permissions").
		Preload("Tenant").
		Where("user_id = ?", user.ID).
		Where("tenant_id = ?", tenantID).
		Where("is_active = ?", true).
		First(&utr).Error

	if err != nil {
		return nil, err
	}

	// 5. Générer les permissions
	permissions := make([]string, len(utr.Role.Permissions))
	for i, perm := range utr.Role.Permissions {
		permissions[i] = perm.Code
	}

	// 6. Créer les nouveaux claims
	newClaims := &utils.JWTClaims{
		UserID:      user.ID,
		Email:       user.Email,
		FullName:    user.FullName(),
		TenantID:    utr.TenantID,
		TenantName:  utr.Tenant.Name,
		RoleID:      utr.RoleID,
		RoleName:    utr.Role.Name,
		RoleLevel:   int(utr.Role.Level),
		Permissions: permissions,
		MFAVerified: !user.MFAEnabled,
		SessionID:   claims.ID, // Conserver le même session ID
	}

	// Si scope spécifique
	if utr.ScopeType != "" {
		newClaims.ScopeType = string(utr.ScopeType)
		if utr.ScopeID != nil {
			newClaims.ScopeID = *utr.ScopeID
		}
	}

	// 7. Générer un nouveau token pair
	return s.jwtManager.GenerateTokenPair(newClaims)
}

// Logout déconnecte un utilisateur
func (s *AuthService) Logout(userID, tenantID, sessionID, ipAddress string) error {
	// Créer un audit log
	var user models.User
	s.db.First(&user, "id = ?", userID)

	s.createAuditLog(&user, tenantID, models.AuditActionLogout, "SUCCESS", ipAddress)

	// TODO: Invalider le token dans une blacklist Redis
	// redis.Set("blacklist:"+sessionID, "1", 7*24*time.Hour)

	return nil
}

// createAuditLog crée un log d'audit
func (s *AuthService) createAuditLog(user *models.User, tenantID string, action models.AuditAction, status, ipAddress string) {
	auditLog := &models.AuditLog{
		UserID:      user.ID,
		Username:    user.Email,
		TenantID:    tenantID,
		Action:      action,
		Resource:    "auth",
		Level:       models.AuditLevelInfo,
		Status:      status,
		Description: string(action) + " for user " + user.Email,
		IPAddress:   ipAddress,
	}

	s.db.Create(auditLog)
}

// RegisterUser enregistre un nouvel utilisateur
func (s *AuthService) RegisterUser(email, password, firstName, lastName string) (*models.User, error) {
	// Vérifier si l'email existe déjà
	var count int64
	s.db.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return nil, errors.New("email already exists")
	}

	// Hash du mot de passe
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Définir la date d'expiration du mot de passe (90 jours)
	passwordExpiry := time.Now().AddDate(0, 0, 90)

	user := &models.User{
		Email:             email,
		Password:          hashedPassword,
		FirstName:         firstName,
		LastName:          lastName,
		Status:            models.UserStatusActive,
		EmailVerified:     false,
		PasswordExpiresAt: &passwordExpiry,
	}

	err = s.db.Create(user).Error
	if err != nil {
		return nil, err
	}

	return user, nil
}

// ChangePassword change le mot de passe d'un utilisateur
func (s *AuthService) ChangePassword(userID, oldPassword, newPassword string) error {
	var user models.User
	err := s.db.First(&user, "id = ?", userID).Error
	if err != nil {
		return err
	}

	// Vérifier l'ancien mot de passe
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword))
	if err != nil {
		return ErrInvalidCredentials
	}

	// Hash du nouveau mot de passe
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Mettre à jour
	now := time.Now()
	passwordExpiry := now.AddDate(0, 0, 90)

	user.Password = hashedPassword
	user.LastPasswordChange = &now
	user.PasswordExpiresAt = &passwordExpiry

	return s.db.Save(&user).Error
}
