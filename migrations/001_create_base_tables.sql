-- Migration 001: Create base tables for multi-tenant RBAC system
-- PostgreSQL with UUID extension

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ==================================
-- TENANTS (Établissements de santé)
-- ==================================
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    code VARCHAR(50) NOT NULL UNIQUE,
    type VARCHAR(50) NOT NULL CHECK (type IN ('HOSPITAL', 'CLINIC', 'LABORATORY', 'PHARMACY')),
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'SUSPENDED', 'INACTIVE')),
    
    -- Informations de l'établissement
    address TEXT,
    city VARCHAR(100),
    postal_code VARCHAR(20),
    country VARCHAR(100) DEFAULT 'France',
    phone VARCHAR(20),
    email VARCHAR(255),
    
    -- Paramètres de sécurité
    mfa_required BOOLEAN DEFAULT true,
    session_timeout INTEGER DEFAULT 1800,
    max_failed_attempts INTEGER DEFAULT 5,
    password_expire_days INTEGER DEFAULT 90,
    
    -- Métadonnées JSON
    metadata JSONB,
    settings JSONB,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Index pour les tenants
CREATE INDEX idx_tenants_status ON tenants(status);
CREATE INDEX idx_tenants_type ON tenants(type);
CREATE INDEX idx_tenants_deleted ON tenants(deleted_at);

-- ==================================
-- POLES (Pôles médicaux)
-- ==================================
CREATE TABLE IF NOT EXISTS poles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) NOT NULL,
    description TEXT,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    UNIQUE(tenant_id, code)
);

CREATE INDEX idx_poles_tenant ON poles(tenant_id);
CREATE INDEX idx_poles_deleted ON poles(deleted_at);

-- ==================================
-- SERVICES (Services médicaux)
-- ==================================
CREATE TABLE IF NOT EXISTS services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    pole_id UUID REFERENCES poles(id) ON DELETE SET NULL,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    UNIQUE(tenant_id, code)
);

CREATE INDEX idx_services_tenant ON services(tenant_id);
CREATE INDEX idx_services_pole ON services(pole_id);
CREATE INDEX idx_services_active ON services(is_active);
CREATE INDEX idx_services_deleted ON services(deleted_at);

-- ==================================
-- USERS (Utilisateurs - Identité globale)
-- ==================================
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    username VARCHAR(100) UNIQUE,
    password VARCHAR(255) NOT NULL,
    
    -- Informations personnelles
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone_number VARCHAR(20),
    
    -- Identifiants professionnels
    national_id VARCHAR(50) UNIQUE, -- RPPS, ADELI
    professional_id VARCHAR(50),
    specialty VARCHAR(100),
    
    -- Statut et sécurité
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE', 'SUSPENDED', 'LOCKED')),
    email_verified BOOLEAN DEFAULT false,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    
    -- MFA
    mfa_enabled BOOLEAN DEFAULT false,
    mfa_secret VARCHAR(255),
    mfa_backup_codes JSONB,
    
    -- Sécurité du compte
    failed_login_attempts INTEGER DEFAULT 0,
    last_failed_login TIMESTAMP WITH TIME ZONE,
    locked_until TIMESTAMP WITH TIME ZONE,
    last_login TIMESTAMP WITH TIME ZONE,
    last_password_change TIMESTAMP WITH TIME ZONE,
    password_expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Métadonnées
    locale VARCHAR(10) DEFAULT 'fr-FR',
    timezone VARCHAR(50) DEFAULT 'Europe/Paris',
    avatar TEXT,
    metadata JSONB,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Index pour les users
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_national_id ON users(national_id);
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_deleted ON users(deleted_at);

-- ==================================
-- ROLES (Rôles RBAC)
-- ==================================
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    level INTEGER NOT NULL, -- Hiérarchie: 1=Patient, 2=Interne, 3=Infirmier, 4=Médecin, etc.
    is_system BOOLEAN DEFAULT false, -- Rôles système non modifiables
    is_active BOOLEAN DEFAULT true,
    
    -- Paramètres de sécurité
    require_mfa BOOLEAN DEFAULT false,
    max_session_time INTEGER DEFAULT 1800,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_roles_level ON roles(level);
CREATE INDEX idx_roles_active ON roles(is_active);
CREATE INDEX idx_roles_deleted ON roles(deleted_at);

-- ==================================
-- PERMISSIONS (Permissions granulaires)
-- ==================================
CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(100) NOT NULL UNIQUE, -- Ex: read:patient:self
    resource VARCHAR(50) NOT NULL, -- patient, dossier, prescription
    action VARCHAR(50) NOT NULL, -- read, write, delete, manage
    scope VARCHAR(50) NOT NULL, -- SELF, SERVICE, HOSPITAL, etc.
    description TEXT,
    is_system BOOLEAN DEFAULT false,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_permissions_resource ON permissions(resource);
CREATE INDEX idx_permissions_action ON permissions(action);
CREATE INDEX idx_permissions_scope ON permissions(scope);
CREATE INDEX idx_permissions_deleted ON permissions(deleted_at);

-- ==================================
-- ROLE_PERMISSIONS (Pivot Role-Permission)
-- ==================================
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    PRIMARY KEY (role_id, permission_id)
);

CREATE INDEX idx_role_permissions_role ON role_permissions(role_id);
CREATE INDEX idx_role_permissions_permission ON role_permissions(permission_id);

-- ==================================
-- USER_TENANT_ROLES (Pivot User-Tenant-Role - CŒUR DU MULTI-TENANT)
-- ==================================
CREATE TABLE IF NOT EXISTS user_tenant_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    
    -- Scope spécifique (optionnel)
    scope_type VARCHAR(50), -- SERVICE, POLE, HOSPITAL
    scope_id UUID, -- ID du service/pole
    
    -- Période de validité
    valid_from TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    valid_to TIMESTAMP WITH TIME ZONE,
    
    -- Statut
    is_active BOOLEAN DEFAULT true,
    status VARCHAR(50) DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'SUSPENDED', 'EXPIRED')),
    
    -- Métadonnées
    assigned_by UUID REFERENCES users(id),
    assign_reason TEXT,
    metadata JSONB,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Contrainte d'unicité : un utilisateur ne peut avoir qu'un seul rôle actif dans un tenant à un moment donné
    UNIQUE(user_id, tenant_id, role_id)
);

-- Index pour user_tenant_roles
CREATE INDEX idx_utr_user ON user_tenant_roles(user_id);
CREATE INDEX idx_utr_tenant ON user_tenant_roles(tenant_id);
CREATE INDEX idx_utr_role ON user_tenant_roles(role_id);
CREATE INDEX idx_utr_user_tenant ON user_tenant_roles(user_id, tenant_id);
CREATE INDEX idx_utr_active ON user_tenant_roles(is_active);
CREATE INDEX idx_utr_valid ON user_tenant_roles(valid_from, valid_to);
CREATE INDEX idx_utr_deleted ON user_tenant_roles(deleted_at);

-- ==================================
-- AUDIT_LOGS (Logs d'audit immuables)
-- ==================================
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Qui ?
    user_id UUID NOT NULL REFERENCES users(id),
    username VARCHAR(255),
    
    -- Où ? (Contexte tenant)
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    
    -- Quoi ?
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(100),
    resource_id UUID,
    
    -- Comment ?
    level VARCHAR(50) NOT NULL DEFAULT 'INFO' CHECK (level IN ('INFO', 'WARNING', 'CRITICAL')),
    status VARCHAR(50) NOT NULL, -- SUCCESS, FAILED, DENIED
    
    -- Détails
    description TEXT,
    changes JSONB,
    metadata JSONB,
    
    -- Contexte technique
    ip_address VARCHAR(45),
    user_agent TEXT,
    request_id UUID,
    
    -- Break-glass (accès d'urgence)
    is_emergency BOOLEAN DEFAULT false,
    emergency_reason TEXT,
    
    -- Timestamp (immuable)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index pour audit_logs (optimisation des requêtes d'audit)
CREATE INDEX idx_audit_user ON audit_logs(user_id);
CREATE INDEX idx_audit_tenant ON audit_logs(tenant_id);
CREATE INDEX idx_audit_action ON audit_logs(action);
CREATE INDEX idx_audit_resource ON audit_logs(resource);
CREATE INDEX idx_audit_created ON audit_logs(created_at DESC);
CREATE INDEX idx_audit_level ON audit_logs(level);
CREATE INDEX idx_audit_emergency ON audit_logs(is_emergency);
CREATE INDEX idx_audit_request ON audit_logs(request_id);

-- ==================================
-- TRIGGERS pour updated_at
-- ==================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Appliquer le trigger à toutes les tables avec updated_at
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_roles_updated_at BEFORE UPDATE ON roles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_permissions_updated_at BEFORE UPDATE ON permissions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_tenant_roles_updated_at BEFORE UPDATE ON user_tenant_roles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_services_updated_at BEFORE UPDATE ON services
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_poles_updated_at BEFORE UPDATE ON poles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==================================
-- COMMENTAIRES
-- ==================================
COMMENT ON TABLE tenants IS 'Établissements de santé (hôpitaux, cliniques)';
COMMENT ON TABLE users IS 'Utilisateurs du système - identité globale unique';
COMMENT ON TABLE roles IS 'Rôles RBAC avec hiérarchie';
COMMENT ON TABLE permissions IS 'Permissions granulaires (action:resource:scope)';
COMMENT ON TABLE user_tenant_roles IS 'Table pivot centrale - associe utilisateurs, tenants et rôles';
COMMENT ON TABLE audit_logs IS 'Logs d''audit immuables pour traçabilité complète';