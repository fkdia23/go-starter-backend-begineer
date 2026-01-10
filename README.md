# Go + Gin + Supabase + GORM + Swagger Setup Guide

## Prerequisites
- Go 1.21+ installed
- VSCode with Go extension
- Supabase project created

## 1. Project Structure

```
start_golang_backend_beginner/
├── cmd/
│   └── api/
│       └── main.go                 ← Entry point
│
├── internal/                       ← `internal/` (PRIVÉ) :
│   ├── config/
│   │   └── config.go              ← Configuration
│   │
│   ├── database/
│   │   └── database.go            ← DB Connection
│   │
│   ├── models/                     ← MODEL
│   │   ├── user.go                (Entity + Logic)
│   │   ├── user_repository.go     (Data Access)
│   │   └── dto.go                 (DTOs)
│   │
│   ├── views/                      ← VIEW
│   │   └── response.go            (Response Formatting)
│   │
│   ├── controllers/                ← CONTROLLER
│   │   └── user_controller.go     (Request Handling)
│   │
│   ├── middleware/
│   │   ├── auth.go                ← Auth Middleware
│   │   └── error.go               ← Error Handling
│   │
│   └── routes/
│       └── routes.go              ← Routes Configuration
│
├── pkg/                            ← Utilities (Public)
│   └── utils/
│       ├── jwt.go
│       └── password.go
│
├── docs/                           ← Swagger (Generated)
├── .env
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## 2. Initialize Project

```bash
mkdir start_golang_backend_beginner && cd start_golang_backend_beginner
go mod init start_golang_backend_beginner
```

## 3. Install Dependencies

```bash
# Web framework
go get -u github.com/gin-gonic/gin

# ORM Supabase/PostgreSQL
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres

# Environment variables
go get -u github.com/joho/godotenv

# Swagger
go get -u github.com/swaggo/swag/cmd/swag
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files

#SDK Supabase officiel pour 
Go go get github.com/supabase-community/supabase-go

# Install swag CLI
go install github.com/swaggo/swag/cmd/swag@latest

# Créer la structure
mkdir -p cmd/api internal/{config,database,models,view,controller,middleware,routes} pkg/{logger,validator,utils} migrations scripts tests/{integration,e2e}

# Créer les fichiers essentiels
touch cmd/api/main.go
touch .env.example .gitignore README.md Makefile
```

## 4. Create `.env` File

```env
DB_HOST=db.your-project.supabase.co
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=postgres
DB_SSLMODE=require
PORT=8080
```

Get your Supabase credentials from: Project Settings → Database → Connection String

# 5. Régénérer Swagger
make swagger

# 8. Générer la doc Swagger
swag init -g cmd/api/main.go -o docs

# 9. Lancer l'application
go run cmd/api/main.go

# Ou utiliser le Makefile
make run









## 5. Quand Mettre dans `internal/` vs `pkg/`

### Dans `internal/` (PRIVÉ) :
- ✅ Code **spécifique à ton application**
- ✅ Détails d'implémentation
- ✅ Logique métier sensible
- ✅ Configuration interne
- ✅ Structures de données internes

**Exemples** :
```
internal/config/        → Config spécifique à TON app
internal/repository/    → TON implémentation de DB
internal/service/       → TA logique métier
internal/handler/       → TES endpoints HTTP
```

### Dans `pkg/` (PUBLIC) :
- ✅ Code **générique et réutilisable**
- ✅ Pas de dépendance au reste de ton app
- ✅ Utilitaires partagés
- ✅ Libraries internes que tu veux partager

**Exemples** :
```
pkg/logger/     → Logger générique (peut être utilisé partout)
pkg/utils/      → Fonctions utilitaires (JWT, hash, etc.)
pkg/response/   → Format de réponse HTTP standard
```

#🚦 Utilisation
# Installation des dépendances
make install

# Générer la documentation Swagger
make swagger

# Lancer l'application
make run

# Accéder à Swagger UI
# http://localhost:8080/swagger/index.html