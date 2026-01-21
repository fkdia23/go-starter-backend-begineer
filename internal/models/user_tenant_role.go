package models

import (
	"time"

	"gorm.io/gorm"
)

// UserTenantRole représente l'affectation d'un utilisateur à un tenant avec un rôle spécifique
// C'est la table PIVOT centrale du système multi-tenant RBAC
type UserTenantRole struct {
	ID       string `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID   string `gorm:"type:uuid;not null;index:idx_user_tenant" json:"user_id"`
	TenantID string `gorm:"type:uuid;not null;index:idx_user_tenant" json:"tenant_id"`
	RoleID   string `gorm:"type:uuid;not null;index" json:"role_id"`

	// Scope spécifique (optionnel)
	ScopeType ScopeType `gorm:"type:varchar(50)" json:"scope_type,omitempty"` // SERVICE, POLE, etc.
	ScopeID   *string   `gorm:"type:uuid" json:"scope_id,omitempty"`          // ID du service/pole

	// Période de validité
	ValidFrom time.Time  `gorm:"not null;default:CURRENT_TIMESTAMP" json:"valid_from"`
	ValidTo   *time.Time `json:"valid_to,omitempty"`

	// Statut
	IsActive bool   `gorm:"default:true;index" json:"is_active"`
	Status   string `gorm:"type:varchar(50);default:'ACTIVE'" json:"status"` // ACTIVE, SUSPENDED, EXPIRED

	// Métadonnées
	AssignedBy   *string `gorm:"type:uuid" json:"assigned_by,omitempty"` // Qui a assigné ce rôle
	AssignReason string  `gorm:"type:text" json:"assign_reason,omitempty"`
	Metadata     JSONMap `gorm:"type:jsonb" json:"metadata,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Tenant Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Role   Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// TableName spécifie le nom de la table
func (UserTenantRole) TableName() string {
	return "user_tenant_roles"
}

// IsValid vérifie si l'affectation est valide à une date donnée
func (utr *UserTenantRole) IsValid(at time.Time) bool {
	if !utr.IsActive {
		return false
	}

	if utr.ValidFrom.After(at) {
		return false
	}

	if utr.ValidTo != nil && utr.ValidTo.Before(at) {
		return false
	}

	return true
}

// IsCurrentlyValid vérifie si l'affectation est valide maintenant
func (utr *UserTenantRole) IsCurrentlyValid() bool {
	return utr.IsValid(time.Now())
}

// BeforeCreate hook pour validation
func (utr *UserTenantRole) BeforeCreate(tx *gorm.DB) error {
	if utr.ValidFrom.IsZero() {
		utr.ValidFrom = time.Now()
	}
	if utr.Status == "" {
		utr.Status = "ACTIVE"
	}
	return nil
}

// BeforeUpdate hook pour mettre à jour le statut
func (utr *UserTenantRole) BeforeUpdate(tx *gorm.DB) error {
	now := time.Now()

	// Mettre à jour le statut si expiré
	if utr.ValidTo != nil && utr.ValidTo.Before(now) {
		utr.Status = "EXPIRED"
		utr.IsActive = false
	}

	return nil
}

// UserTenantRoleQuery helper pour les requêtes complexes
type UserTenantRoleQuery struct {
	UserID   *string
	TenantID *string
	RoleID   *string
	IsActive *bool
	AtTime   *time.Time
}

// ApplyFilters applique les filtres à une requête GORM
func (q *UserTenantRoleQuery) ApplyFilters(db *gorm.DB) *gorm.DB {
	if q.UserID != nil {
		db = db.Where("user_id = ?", *q.UserID)
	}
	if q.TenantID != nil {
		db = db.Where("tenant_id = ?", *q.TenantID)
	}
	if q.RoleID != nil {
		db = db.Where("role_id = ?", *q.RoleID)
	}
	if q.IsActive != nil {
		db = db.Where("is_active = ?", *q.IsActive)
	}
	if q.AtTime != nil {
		db = db.Where("valid_from <= ?", *q.AtTime).
			Where("(valid_to IS NULL OR valid_to > ?)", *q.AtTime)
	}
	return db
}
