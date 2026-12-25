# Mission : Construire une API de chat en temps réel en Go (WebSocket)

Tu es un développeur backend Go senior. Construis un projet complet, propre et testé,
nommé `gochat`, dans le répertoire courant.

## 🎯 Objectif
Une API de chat en temps réel supportant :
- Authentification par JWT (register / login)
- Rooms (salons) : création, liste, rejoindre
- Messagerie temps réel via WebSocket (broadcast par room)
- Historique des messages persisté en base
- Présence : liste des utilisateurs connectés par room

## 🛠️ Stack imposée
- **Go 1.22+** (utilise `net/http` + `slog` de la stdlib)
- Routeur : `github.com/go-chi/chi/v5`
- WebSocket : `github.com/coder/websocket` (ex-nhooyr) OU `github.com/gorilla/websocket`
- Base de données : **PostgreSQL** via `github.com/jackc/pgx/v5` + `pgx` pour les requêtes
- Migrations : `github.com/golang-migrate/migrate/v4`
- Auth : JWT avec `github.com/golang-jwt/jwt/v5`, mots de passe hashés avec `golang.org/x/crypto/bcrypt`
- Config : variables d'env via `github.com/caarlos0/env/v11`
- Tests : `testing` stdlib + `github.com/stretchr/testify` + `github.com/testcontainers/testcontainers-go` pour l'intégration
- Déploiement : `Dockerfile` multi-stage + `docker-compose.yml` (app + postgres)

## 📐 Architecture attendue
Structure type **hexagonale / clean** :

├── cmd/api/main.go
├── internal/
│ ├── config/ # chargement env
│ ├── domain/ # entités (User, Room, Message)
│ ├── auth/ # JWT, password hashing
│ ├── user/ # repository, service, handler
│ ├── room/ # repository, service, handler
│ ├── message/ # repository, service, handler
│ ├── ws/ # hub, client, upgrader, handlers WS
│ ├── middleware/ # auth, logging, recovery, CORS
│ └── httpx/ # helpers réponse JSON, erreurs
├── migrations/
├── sqlc.yaml
├── queries/ # requêtes SQL pour sqlc
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── .env.example
└── README.md
