package models

import (
	"time"

	"gorm.io/gorm"
)

// AuditAction définit les types d'actions auditées
type AuditAction string

const (
	// Authentification
	AuditActionLogin          AuditAction = "LOGIN"
	AuditActionLogout         AuditAction = "LOGOUT"
	AuditActionLoginFailed    AuditAction = "LOGIN_FAILED"
	AuditActionMFAVerified    AuditAction = "MFA_VERIFIED"
	AuditActionMFAFailed      AuditAction = "MFA_FAILED"
	AuditActionPasswordChange AuditAction = "PASSWORD_CHANGE"

	// Données médicales
	AuditActionPatientView   AuditAction = "PATIENT_VIEW"
	AuditActionPatientCreate AuditAction = "PATIENT_CREATE"
	AuditActionPatientUpdate AuditAction = "PATIENT_UPDATE"
	AuditActionPatientDelete AuditAction = "PATIENT_DELETE"

	AuditActionDossierView   AuditAction = "DOSSIER_VIEW"
	AuditActionDossierCreate AuditAction = "DOSSIER_CREATE"
	AuditActionDossierUpdate AuditAction = "DOSSIER_UPDATE"

	// Administration
	AuditActionUserCreate AuditAction = "USER_CREATE"
	AuditActionUserUpdate AuditAction = "USER_UPDATE"
	AuditActionUserDelete AuditAction = "USER_DELETE"

	AuditActionRoleAssign AuditAction = "ROLE_ASSIGN"
	AuditActionRoleRevoke AuditAction = "ROLE_REVOKE"

	// Urgences (Break-glass)
	AuditActionEmergencyAccess AuditAction = "EMERGENCY_ACCESS"
)

// AuditLevel définit le niveau de criticité de l'audit
type AuditLevel string

const (
	AuditLevelInfo     AuditLevel = "INFO"
	AuditLevelWarning  AuditLevel = "WARNING"
	AuditLevelCritical AuditLevel = "CRITICAL"
)

// AuditLog représente une entrée d'audit immuable
type AuditLog struct {
	ID string `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`

	// Qui ?
	UserID   string `gorm:"type:uuid;not null;index:idx_audit_user" json:"user_id"`
	Username string `gorm:"type:varchar(255)" json:"username"`

	// Où ? (Contexte tenant)
	TenantID string `gorm:"type:uuid;not null;index:idx_audit_tenant" json:"tenant_id"`

	// Quoi ?
	Action     AuditAction `gorm:"type:varchar(100);not null;index" json:"action"`
	Resource   string      `gorm:"type:varchar(100);index" json:"resource"` // Type de ressource (patient, dossier, etc.)
	ResourceID *string     `gorm:"type:uuid" json:"resource_id,omitempty"`  // ID de la ressource

	// Comment ?
	Level  AuditLevel `gorm:"type:varchar(50);not null;default:'INFO'" json:"level"`
	Status string     `gorm:"type:varchar(50);not null" json:"status"` // SUCCESS, FAILED, DENIED

	// Détails
	Description string  `gorm:"type:text" json:"description"`
	Changes     JSONMap `gorm:"type:jsonb" json:"changes,omitempty"` // Changements effectués
	Metadata    JSONMap `gorm:"type:jsonb" json:"metadata,omitempty"`

	// Contexte technique
	IPAddress string `gorm:"type:varchar(45)" json:"ip_address"` // IPv4 ou IPv6
	UserAgent string `gorm:"type:text" json:"user_agent,omitempty"`
	RequestID string `gorm:"type:uuid;index" json:"request_id,omitempty"` // Pour tracer les requêtes

	// Break-glass (accès d'urgence)
	IsEmergency     bool    `gorm:"default:false;index" json:"is_emergency"`
	EmergencyReason *string `gorm:"type:text" json:"emergency_reason,omitempty"`

	// Timestamp (immuable)
	CreatedAt time.Time `gorm:"not null;index:idx_audit_created" json:"created_at"`

	// Relations (pour faciliter les requêtes)
	User   User   `gorm:"foreignKey:UserID" json:"-"`
	Tenant Tenant `gorm:"foreignKey:TenantID" json:"-"`
}

// TableName spécifie le nom de la table
func (AuditLog) TableName() string {
	return "audit_logs"
}

// BeforeCreate empêche la modification après création (immuabilité)
func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	if a.Level == "" {
		a.Level = AuditLevelInfo
	}
	return nil
}

// BeforeUpdate empêche toute modification (les logs sont immuables)
func (a *AuditLog) BeforeUpdate(tx *gorm.DB) error {
	return gorm.ErrInvalidTransaction // Bloquer les mises à jour
}

// BeforeDelete empêche la suppression (les logs sont immuables)
func (a *AuditLog) BeforeDelete(tx *gorm.DB) error {
	return gorm.ErrInvalidTransaction // Bloquer les suppressions
}

// AuditLogQuery helper pour les requêtes d'audit
type AuditLogQuery struct {
	UserID      *string
	TenantID    *string
	Action      *AuditAction
	Resource    *string
	Level       *AuditLevel
	Status      *string
	IsEmergency *bool
	StartDate   *time.Time
	EndDate     *time.Time
	IPAddress   *string
	Limit       int
	Offset      int
}

// ApplyFilters applique les filtres à une requête GORM
func (q *AuditLogQuery) ApplyFilters(db *gorm.DB) *gorm.DB {
	if q.UserID != nil {
		db = db.Where("user_id = ?", *q.UserID)
	}
	if q.TenantID != nil {
		db = db.Where("tenant_id = ?", *q.TenantID)
	}
	if q.Action != nil {
		db = db.Where("action = ?", *q.Action)
	}
	if q.Resource != nil {
		db = db.Where("resource = ?", *q.Resource)
	}
	if q.Level != nil {
		db = db.Where("level = ?", *q.Level)
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}
	if q.IsEmergency != nil {
		db = db.Where("is_emergency = ?", *q.IsEmergency)
	}
	if q.StartDate != nil {
		db = db.Where("created_at >= ?", *q.StartDate)
	}
	if q.EndDate != nil {
		db = db.Where("created_at <= ?", *q.EndDate)
	}
	if q.IPAddress != nil {
		db = db.Where("ip_address = ?", *q.IPAddress)
	}

	if q.Limit > 0 {
		db = db.Limit(q.Limit)
	}
	if q.Offset > 0 {
		db = db.Offset(q.Offset)
	}

	return db.Order("created_at DESC")
}

// CreateAuditLog est une fonction helper pour créer des logs d'audit
func CreateAuditLog(db *gorm.DB, log *AuditLog) error {
	return db.Create(log).Error
}
