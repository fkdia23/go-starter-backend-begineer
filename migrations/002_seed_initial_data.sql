-- Migration 002: Seed initial data for RBAC system
-- Données initiales pour le système hospitalier multi-tenant

-- ==================================
-- RÔLES (Hiérarchie hospitalière)
-- ==================================

-- Patient (niveau 1)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Patient', 'PATIENT', 'Patient de l''établissement', 1, true, false);

-- Interne (niveau 2)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Interne', 'INTERNE', 'Médecin en formation', 2, true, true);

-- Infirmier (niveau 3)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Infirmier', 'INFIRMIER', 'Infirmier diplômé d''État', 3, true, true);

-- Médecin (niveau 4)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Médecin', 'MEDECIN', 'Médecin praticien', 4, true, true);

-- Chef de Service (niveau 5)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Chef de Service', 'CHEF_SERVICE', 'Responsable d''un service médical', 5, true, true);

-- Directeur Général (niveau 6)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Directeur Général', 'DIRECTEUR', 'Directeur de l''établissement', 6, true, true);

-- Super Directeur (niveau 7)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Super Directeur', 'SUPER_DIRECTEUR', 'Directeur multi-établissements', 7, true, true);

-- Administrateur Système (niveau 8)
INSERT INTO roles (id, name, code, description, level, is_system, require_mfa)
VALUES 
    (gen_random_uuid(), 'Administrateur Système', 'ADMIN', 'Administrateur technique de la plateforme', 8, true, true);

-- ==================================
-- PERMISSIONS (Granulaires par ressource)
-- ==================================

-- ========== PATIENTS ==========
-- Lecture
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Lire ses propres données patient', 'read:patient:self', 'patient', 'read', 'SELF', 'Accès en lecture à ses propres données', true),
    ('Lire les patients du service', 'read:patient:service', 'patient', 'read', 'SERVICE', 'Accès en lecture aux patients du service', true),
    ('Lire les patients du pôle', 'read:patient:pole', 'patient', 'read', 'POLE', 'Accès en lecture aux patients du pôle', true),
    ('Lire les patients de l''hôpital', 'read:patient:hospital', 'patient', 'read', 'HOSPITAL', 'Accès en lecture à tous les patients', true),
    ('Lire les patients du système', 'read:patient:system', 'patient', 'read', 'SYSTEM', 'Accès en lecture plateforme', true);

-- Écriture
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Modifier ses propres données patient', 'write:patient:self', 'patient', 'write', 'SELF', 'Modification de ses propres données', true),
    ('Modifier les patients du service', 'write:patient:service', 'patient', 'write', 'SERVICE', 'Modification des patients du service', true),
    ('Modifier les patients de l''hôpital', 'write:patient:hospital', 'patient', 'write', 'HOSPITAL', 'Modification de tous les patients', true);

-- Création
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Créer des patients', 'create:patient:service', 'patient', 'create', 'SERVICE', 'Création de dossiers patients', true);

-- Suppression
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Supprimer des patients', 'delete:patient:hospital', 'patient', 'delete', 'HOSPITAL', 'Suppression de dossiers patients', true);

-- ========== DOSSIERS MÉDICAUX ==========
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Lire son dossier médical', 'read:dossier:self', 'dossier', 'read', 'SELF', 'Consultation de son dossier', true),
    ('Lire les dossiers du service', 'read:dossier:service', 'dossier', 'read', 'SERVICE', 'Consultation des dossiers du service', true),
    ('Lire les dossiers de l''hôpital', 'read:dossier:hospital', 'dossier', 'read', 'HOSPITAL', 'Consultation de tous les dossiers', true),
    ('Modifier les dossiers du service', 'write:dossier:service', 'dossier', 'write', 'SERVICE', 'Modification des dossiers du service', true),
    ('Modifier les dossiers de l''hôpital', 'write:dossier:hospital', 'dossier', 'write', 'HOSPITAL', 'Modification de tous les dossiers', true);

-- ========== PRESCRIPTIONS ==========
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Lire ses prescriptions', 'read:prescription:self', 'prescription', 'read', 'SELF', 'Consultation de ses prescriptions', true),
    ('Lire les prescriptions du service', 'read:prescription:service', 'prescription', 'read', 'SERVICE', 'Consultation des prescriptions du service', true),
    ('Créer des prescriptions', 'create:prescription:service', 'prescription', 'create', 'SERVICE', 'Création de prescriptions', true),
    ('Modifier des prescriptions', 'write:prescription:service', 'prescription', 'write', 'SERVICE', 'Modification de prescriptions', true),
    ('Annuler des prescriptions', 'delete:prescription:service', 'prescription', 'delete', 'SERVICE', 'Annulation de prescriptions', true);

-- ========== UTILISATEURS ==========
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Gérer les utilisateurs du service', 'manage:users:service', 'users', 'manage', 'SERVICE', 'Gestion des utilisateurs du service', true),
    ('Gérer les utilisateurs de l''hôpital', 'manage:users:hospital', 'users', 'manage', 'HOSPITAL', 'Gestion de tous les utilisateurs', true),
    ('Gérer les utilisateurs du système', 'manage:users:system', 'users', 'manage', 'SYSTEM', 'Gestion plateforme des utilisateurs', true);

-- ========== RÔLES ET PERMISSIONS ==========
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Gérer les rôles de l''hôpital', 'manage:roles:hospital', 'roles', 'manage', 'HOSPITAL', 'Gestion des rôles', true),
    ('Gérer les rôles du système', 'manage:roles:system', 'roles', 'manage', 'SYSTEM', 'Gestion plateforme des rôles', true);

-- ========== ACCÈS D'URGENCE ==========
INSERT INTO permissions (name, code, resource, action, scope, description, is_system)
VALUES 
    ('Accès d''urgence (Break-glass)', 'emergency:access:hospital', 'emergency', 'access', 'HOSPITAL', 'Accès d''urgence aux données', true);

-- ==================================
-- ATTRIBUTION DES PERMISSIONS AUX RÔLES
-- ==================================

-- ========== PATIENT ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'PATIENT'
AND p.code IN (
    'read:patient:self',
    'read:dossier:self',
    'read:prescription:self'
);

-- ========== INTERNE ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'INTERNE'
AND p.code IN (
    'read:patient:service',
    'read:dossier:service',
    'write:dossier:service',
    'read:prescription:service'
);

-- ========== INFIRMIER ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'INFIRMIER'
AND p.code IN (
    'read:patient:service',
    'write:patient:service',
    'read:dossier:service',
    'write:dossier:service',
    'read:prescription:service'
);

-- ========== MÉDECIN ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'MEDECIN'
AND p.code IN (
    'read:patient:service',
    'write:patient:service',
    'create:patient:service',
    'read:dossier:service',
    'write:dossier:service',
    'read:prescription:service',
    'create:prescription:service',
    'write:prescription:service',
    'delete:prescription:service'
);

-- ========== CHEF DE SERVICE ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'CHEF_SERVICE'
AND p.code IN (
    'read:patient:service',
    'write:patient:service',
    'create:patient:service',
    'read:dossier:service',
    'write:dossier:service',
    'read:prescription:service',
    'create:prescription:service',
    'write:prescription:service',
    'delete:prescription:service',
    'manage:users:service'
);

-- ========== DIRECTEUR ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'DIRECTEUR'
AND p.code IN (
    'read:patient:hospital',
    'write:patient:hospital',
    'delete:patient:hospital',
    'read:dossier:hospital',
    'write:dossier:hospital',
    'manage:users:hospital',
    'manage:roles:hospital',
    'emergency:access:hospital'
);

-- ========== SUPER DIRECTEUR ==========
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'SUPER_DIRECTEUR'
AND p.code LIKE '%:hospital' OR p.code LIKE '%:system';

-- ========== ADMIN ==========
-- L'admin a toutes les permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.code = 'ADMIN';

-- ==================================
-- TENANTS DE DÉMONSTRATION
-- ==================================

INSERT INTO tenants (id, name, code, type, status)
VALUES 
    (gen_random_uuid(), 'Hôpital Universitaire de Paris', 'HUP', 'HOSPITAL', 'ACTIVE'),
    (gen_random_uuid(), 'Clinique Saint-Louis', 'CSL', 'CLINIC', 'ACTIVE'),
    (gen_random_uuid(), 'Centre Hospitalier de Lyon', 'CHL', 'HOSPITAL', 'ACTIVE');

-- ==================================
-- SERVICES ET PÔLES EXEMPLES
-- ==================================

-- Récupérer l'ID du premier tenant
DO $$
DECLARE
    tenant_id_hup UUID;
    pole_cardio_id UUID;
    pole_urgences_id UUID;
BEGIN
    SELECT id INTO tenant_id_hup FROM tenants WHERE code = 'HUP' LIMIT 1;
    
    -- Pôles
    INSERT INTO poles (id, tenant_id, name, code, description)
    VALUES 
        (gen_random_uuid(), tenant_id_hup, 'Pôle Cardiovasculaire', 'CARDIO', 'Pôle spécialisé en cardiologie')
    RETURNING id INTO pole_cardio_id;
    
    INSERT INTO poles (id, tenant_id, name, code, description)
    VALUES 
        (gen_random_uuid(), tenant_id_hup, 'Pôle Urgences', 'URG', 'Pôle des urgences')
    RETURNING id INTO pole_urgences_id;
    
    -- Services
    INSERT INTO services (tenant_id, pole_id, name, code, description)
    VALUES 
        (tenant_id_hup, pole_cardio_id, 'Cardiologie', 'CARDIO', 'Service de cardiologie'),
        (tenant_id_hup, pole_cardio_id, 'Chirurgie Cardiaque', 'CHIR_CARDIO', 'Chirurgie cardiaque'),
        (tenant_id_hup, pole_urgences_id, 'Urgences Adultes', 'URG_ADULTES', 'Service des urgences adultes'),
        (tenant_id_hup, pole_urgences_id, 'Urgences Pédiatriques', 'URG_PEDIATRIE', 'Service des urgences pédiatriques');
END $$;

-- ==================================
-- UTILISATEUR ADMIN PAR DÉFAUT
-- ==================================
-- Mot de passe: Admin@2024! (à changer en production)
INSERT INTO users (id, email, username, password, first_name, last_name, status, email_verified, mfa_enabled)
VALUES 
    (gen_random_uuid(), 
     'admin@hospital-platform.fr', 
     'admin', 
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', -- bcrypt hash of "Admin@2024!"
     'Administrateur', 
     'Système', 
     'ACTIVE', 
     true, 
     true);

-- Associer l'admin au premier tenant avec le rôle ADMIN
DO $$
DECLARE
    admin_user_id UUID;
    admin_role_id UUID;
    first_tenant_id UUID;
BEGIN
    SELECT id INTO admin_user_id FROM users WHERE email = 'admin@hospital-platform.fr';
    SELECT id INTO admin_role_id FROM roles WHERE code = 'ADMIN';
    SELECT id INTO first_tenant_id FROM tenants WHERE code = 'HUP';
    
    INSERT INTO user_tenant_roles (user_id, tenant_id, role_id, scope_type, is_active)
    VALUES (admin_user_id, first_tenant_id, admin_role_id, 'HOSPITAL', true);
END $$;

-- ==================================
-- COMMENTAIRES FINAUX
-- ==================================
COMMENT ON TABLE role_permissions IS 'Les permissions sont assignées aux rôles, pas directement aux utilisateurs';
COMMENT ON TABLE user_tenant_roles IS 'Chaque combinaison User+Tenant définit un contexte de sécurité unique';