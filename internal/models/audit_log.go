package models

import (
	"time"

	"gorm.io/gorm"
)

// AuditAction définit les types d'actions auditables
type AuditAction string

const (
	// User actions
	AuditActionUserCreate AuditAction = "USER_CREATE"
	AuditActionUserUpdate AuditAction = "USER_UPDATE"
	AuditActionUserDelete AuditAction = "USER_DELETE"
	AuditActionUserLogin  AuditAction = "USER_LOGIN"
	AuditActionUserLogout AuditAction = "USER_LOGOUT"

	// Role actions
	AuditActionRoleCreate AuditAction = "ROLE_CREATE"
	AuditActionRoleUpdate AuditAction = "ROLE_UPDATE"
	AuditActionRoleDelete AuditAction = "ROLE_DELETE"
	AuditActionRoleAssign AuditAction = "ROLE_ASSIGN"
	AuditActionRoleRevoke AuditAction = "ROLE_REVOKE"

	// Permission actions
	AuditActionPermissionCreate AuditAction = "PERMISSION_CREATE"
	AuditActionPermissionAssign AuditAction = "PERMISSION_ASSIGN"
	AuditActionPermissionRevoke AuditAction = "PERMISSION_REVOKE"

	// Tenant actions
	AuditActionTenantCreate AuditAction = "TENANT_CREATE"
	AuditActionTenantUpdate AuditAction = "TENANT_UPDATE"
	AuditActionTenantDelete AuditAction = "TENANT_DELETE"

	// Emergency actions
	AuditActionEmergencyAccess AuditAction = "EMERGENCY_ACCESS"
)

// AuditLevel définit les niveaux de gravité
type AuditLevel string

const (
	AuditLevelInfo     AuditLevel = "INFO"
	AuditLevelWarning  AuditLevel = "WARNING"
	AuditLevelError    AuditLevel = "ERROR"
	AuditLevelCritical AuditLevel = "CRITICAL"
)

// AuditLog représente un log d'audit
type AuditLog struct {
	ID          string      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID      string      `gorm:"type:uuid;not null;index" json:"user_id"`
	Username    string      `gorm:"type:varchar(255)" json:"username"`
	TenantID    string      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Action      AuditAction `gorm:"type:varchar(50);not null;index" json:"action"`
	Resource    string      `gorm:"type:varchar(100);not null" json:"resource"`
	ResourceID  *string     `gorm:"type:uuid" json:"resource_id,omitempty"`
	Level       AuditLevel  `gorm:"type:varchar(20);not null" json:"level"`
	Status      string      `gorm:"type:varchar(20);not null" json:"status"`
	Description string      `gorm:"type:text" json:"description"`
	IPAddress   string      `gorm:"type:varchar(45)" json:"ip_address"`
	UserAgent   string      `gorm:"type:text" json:"user_agent"`
	IsEmergency bool        `gorm:"default:false" json:"is_emergency"`

	EmergencyReason *string `gorm:"type:text" json:"emergency_reason,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName spécifie le nom de la table
func (AuditLog) TableName() string {
	return "audit_logs"
}
