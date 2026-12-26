# gochat

API de chat en temps réel écrite en Go : authentification JWT, salons (`rooms`), historique des messages persisté dans PostgreSQL et diffusion temps réel via WebSocket.

## Fonctionnalités

- Inscription / connexion avec mot de passe hashé (bcrypt) et JWT (HS256, expiration 24 h)
- Création, liste et consultation des rooms (routes protégées)
- Historique paginé des messages d'une room (`before` + `limit`)
- WebSocket par room avec authentification JWT et diffusion (`broadcast`) instantanée
- Présence par room (`presence`), événements système `user_joined` et `user_left`
- Rate limiting par IP sur `/api/v1/auth/login`, logs structurés `slog`
- Arrêt propre du serveur HTTP et des connexions WebSocket (`SIGINT`/`SIGTERM`)
- Tests unitaires et test d'intégration WebSocket (PostgreSQL via Testcontainers)

## Architecture

```
Client HTTP / WebSocket
          │
          ▼
   chi.Router + middlewares (logging, recoverer, CORS, auth, rate limit)
          │
          ├── user handler    → user service    → user repo    ─┐
          ├── room handler    → room service    → room repo    ─┼─→ sqlc → pgxpool → PostgreSQL
          ├── message handler → message service → message repo ─┘
          └── ws handler      → Hub [+ une goroutine par RoomHub] → Client (readPump / writePump)
                                                                        │
                                                                        └─→ message service (persistance)
```

```
backend/
├── cmd/
│   ├── api/main.go          # point d'entrée HTTP + WS, graceful shutdown
│   └── migrate/main.go      # applique les migrations (make migrate-up)
├── internal/
│   ├── app/                 # câblage des dépendances et du routeur chi
│   ├── auth/                # JWT, bcrypt, contexte userID
│   ├── config/              # chargement des variables d'env
│   ├── db/                  # code sqlc généré + helpers/migrations
│   ├── domain/              # entités User, Room, Message et erreurs métier
│   ├── httpx/               # helpers JSON/erreurs HTTP
│   ├── message/             # repository, service, handler des messages
│   ├── middleware/          # auth, logging, recoverer, CORS, rate limit
│   ├── room/                # repository, service, handler des rooms
│   ├── user/                # repository, service, handler auth/user
│   └── ws/                  # Hub, RoomHub, Client, handler WebSocket
├── migrations/              # migrations SQL + embed.FS
├── queries/                 # requêtes SQL pour sqlc
├── sqlc.yaml
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

Le paquet `internal/ws` repose sur un `Hub` qui possède une map `roomID -> *RoomHub`. Chaque `RoomHub` est piloté par une seule goroutine qui possède la map des clients et reçoit les événements via les channels `register`, `unregister` et `broadcast`. Les messages sont d'abord persistés en base par le `readPump` du client, puis envoyés au hub pour être diffusés à toute la room. Le `writePump` est l'unique écrivain sur la socket et gère les `ping/pong` de keep-alive.

## Prérequis

- Go 1.22+ (testé avec Go 1.26)
- Docker et Docker Compose (pour PostgreSQL et les tests d'intégration)
- `sqlc` uniquement pour régénérer le code de la base : `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- `curl` et éventuellement `jq` pour les exemples ci-dessous

## Configuration

Les variables d'environnement sont lues via `caarlos0/env`. `godotenv` charge automatiquement `.env` depuis le répertoire courant, sans remplacer les variables déjà définies dans l'environnement. Le fichier `.env.example` sert de modèle.

| Variable | Défaut | Description |
| --- | --- | --- |
| `APP_ENV` | `dev` | `production`/`prod` active les logs `slog` en JSON, sinon texte |
| `PORT` | `8080` | Port d'écoute HTTP |
| `DATABASE_URL` | `postgres://gochat:gochat@localhost:5432/gochat?sslmode=disable` | DSN PostgreSQL |
| `JWT_SECRET` | `dev-secret-change-me` | Secret de signature JWT (minimum 16 caractères, à changer en production) |

Les migrations sont embarquées dans le binaire et appliquées automatiquement au démarrage de l'API (idempotent). `make migrate-up` permet aussi de les appliquer explicitement.

## Administration

Les comptes ont un champ `is_admin`, initialement `false`. Il n'existe pas de route publique pour modifier les rôles. Après avoir appliqué les migrations, utilisez la commande CLI depuis `backend/` pour promouvoir un compte identifié par son nom d'utilisateur ou son e-mail :

```bash
make migrate-up
go run ./cmd/promote alice
go run ./cmd/promote alice@example.com
```

Pour révoquer les droits administrateur :

```bash
go run ./cmd/promote --revoke alice
```

La commande lit `DATABASE_URL` depuis l'environnement ou `.env` et échoue si le compte n'existe pas. Le statut apparaît dans la réponse de connexion sous `user.is_admin`.

## Démarrage rapide

```bash
cp .env.example .env      # optionnel : ajuster les variables
make docker-up            # démarre PostgreSQL et attend qu'il soit prêt
make run                  # applique les migrations puis lance l'API sur :8080
```

Pour lancer l'application et PostgreSQL dans Docker :

```bash
docker compose up --build   # construit l'image et démarre app + postgres
make docker-down            # arrête et supprime les conteneurs
```

## API

Les pages de connexion et d'inscription sont disponibles séparément sur `/login` et `/register`. La page de test interactive, à `http://localhost:8080/` (également `/test`), permet ensuite de créer et lister des salons, consulter l'historique et échanger des messages WebSocket. Le jeton est conservé dans la session du navigateur pour permettre le retour depuis la page de connexion. La documentation HTML de l'API est disponible sur `/docs` et le tableau de bord administrateur sur `/admin`.

Base : `http://localhost:8080`. Les routes protégées attendent l'en-tête `Authorization: Bearer <token>`.

| Méthode | Route | Auth | Corps / paramètres | Réponse |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/auth/register` | non | `{"username","email","password"}` | `201` utilisateur créé |
| `POST` | `/api/v1/auth/login` | non (rate limité) | `{"email","password"}` ou `{"username","password"}` | `200 {"token","user"}` |
| `GET` | `/api/v1/rooms` | oui | — | `200` tableau de rooms |
| `POST` | `/api/v1/rooms` | oui | `{"name"}` | `201` room créée |
| `GET` | `/api/v1/rooms/{id}` | oui | — | `200` room |
| `GET` | `/api/v1/rooms/{id}/messages` | oui | `?before=<RFC3339>&limit=<1-100>` | `200 {"messages":[...],"next_before":...}` |
| `GET` | `/api/v1/admin/dashboard` | administrateur | — | `200` statistiques et listes récentes, `403` sans rôle admin |
| `GET` | `/ws` | JWT en query ou header | `?room_id=<id>&token=<jwt>` | upgrade WebSocket |
| `GET` | `/healthz` | non | — | `200 {"status":"ok"}` |

### Exemples `curl`

```bash
# Créer deux utilisateurs
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","email":"alice@example.com","password":"password123"}'

curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"bob","email":"bob@example.com","password":"password123"}'

# Se connecter et récupérer le JWT
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password123"}' | jq -r .token)

# Créer une room
ROOM=$(curl -s -X POST http://localhost:8080/api/v1/rooms \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"name":"general"}' | jq -r .id)

# Lister les rooms et l'historique (du plus récent au plus ancien)
curl -s http://localhost:8080/api/v1/rooms \
  -H "Authorization: Bearer $TOKEN"

curl -s "http://localhost:8080/api/v1/rooms/$ROOM/messages?limit=50" \
  -H "Authorization: Bearer $TOKEN"
```

## WebSocket

### Client JavaScript

```js
const token = "COLLER_LE_JWT_ICI";
const roomId = "COLLER_L_ID_DE_ROOM_ICI";

const ws = new WebSocket(`ws://localhost:8080/ws?room_id=${roomId}&token=${encodeURIComponent(token)}`);

ws.onopen = () => {
  ws.send(JSON.stringify({ content: "Bonjour depuis le navigateur !" }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === "message") {
    console.log(`${data.username}: ${data.content} (${data.created_at})`);
  } else {
    console.log(data); // presence, user_joined, user_left, error
  }
};
```

Avec `wscat`, le même flux s'utilise avec l'URL complète :

```bash
wscat -c "ws://localhost:8080/ws?room_id=$ROOM&token=$TOKEN"
# puis envoyer par exemple : Bonjour !
```

Un message client peut être envoyé en texte brut ou sous la forme `{"content":"..."}`. Il est validé (non vide, 2000 caractères maximum), persisté en base puis diffusé à la room sous la forme :

```json
{
  "type": "message",
  "room_id": "...",
  "user_id": "...",
  "username": "alice",
  "content": "Bonjour !",
  "created_at": "2026-01-02T03:04:05.123456Z"
}
```

Autres événements émis par le serveur : `user_joined` et `user_left` (avec `room_id`, `user_id`, `username`, `created_at`), `presence` (avec `users: [{user_id, username}, ...]`), et `error` (`{"type":"error","message":"..."}`) en cas de message invalide.

## Tests

```bash
make test                # go test ./... (inclut l'intégration, Docker requis)
make test-integration    # go test -count=1 ./internal/ws -run Integration
go test -race ./...
```

- Tests unitaires : `internal/auth` (génération/validation JWT, bcrypt, contexte), `internal/domain` (erreurs et sérialisation), `internal/ws` (Hub/RoomHub avec clients mockés : diffusion, présence, déconnexion, arrêt).
- Test d'intégration : démarre PostgreSQL via Testcontainers, monte l'application avec `httptest.Server`, crée deux utilisateurs et une room, ouvre deux clients WebSocket dans la même room, vérifie la réception du message en temps réel par les deux clients puis sa présence dans l'historique HTTP.

## Makefile

| Cible | Effet |
| --- | --- |
| `make run` | Lance l'API (`go run ./cmd/api`) avec les variables de `.env` si présent |
| `make build` | Compile le binaire dans `bin/api` |
| `make test` | Lance tous les tests (`go test ./...`) |
| `make test-integration` | Lance uniquement le test d'intégration WebSocket |
| `make migrate-up` | Applique les migrations via `cmd/migrate` |
| `make sqlc` | Régénère `internal/db` depuis `queries/` et `sqlc.yaml` |
| `make docker-up` | Démarre PostgreSQL et attend le healthcheck |
| `make docker-down` | Arrête la stack Docker |

## Décisions

- **Architecture hexagonale** : les handlers dépendent de services, les services d'interfaces de repositories définies côté consommateur (`Store`, `RoomGetter`, `MessageService`), et les implémentations PostgreSQL s'appuient sur le code généré par sqlc dans `internal/db`. Le câblage est centralisé dans `internal/app` pour être partagé entre `cmd/api` et le test d'intégration.
- **sqlc + pgx/v5** : les UUID PostgreSQL sont mappés vers `github.com/google/uuid.UUID` et les `TIMESTAMPTZ` vers `time.Time` via des overrides dans `sqlc.yaml`. Le schéma sqlc pointe sur le fichier de migration `up` pour éviter que les migrations `down` ne perturbent l'analyse. Le code généré est versionné ; `make sqlc` le régénère.
- **Identifiants UUID** : générés par PostgreSQL (`gen_random_uuid()`), exposés en chaînes dans le domaine et les réponses JSON. Les messages référencent `room_id` et `user_id` par clé étrangère.
- **Migrations** : `golang-migrate/v4` avec source `iofs` embarquée dans le binaire via `embed.FS` et driver `pgx/v5` (le DSN `postgres://` est converti en `pgx5://`). Elles sont appliquées automatiquement au démarrage pour que `make docker-up && make run` fonctionne sans étape manuelle ; `make migrate-up` reste disponible.
- **Concurrence WebSocket** : le `Hub` protège la map des rooms par un mutex et lance une goroutine `RoomHub.run` par room. Cette goroutine est la seule à modifier `clients` et à écrire dans les channels `send` des clients, ce qui évite les fermetures/écritures concurrentes. `readPump` persiste le message avant de le pousser dans `broadcast` (ordre garanti par room) ; `writePump` est l'unique écrivain de la socket et gère les pings. La diffusion est non bloquante (les événements sont abandonnés pour un client trop lent) pour ne jamais bloquer la room. `Hub.Close` annule un contexte dérivé et attend les goroutines des rooms et des handlers via `WaitGroup`.
- **Présence** : maintenue en mémoire par room à partir des clients connectés, dédupliquée par `user_id` et triée pour des réponses déterministes. Elle est réinitialisée au redémarrage du serveur.
- **Authentification** : JWT HS256, sujet = `user_id`, claim `username`, expiration 24 h, issuer `gochat`. Les mots de passe sont hashés avec bcrypt (coût par défaut). Le WebSocket accepte le token en query ou via `Authorization: Bearer`. L'authentification reposant sur un token explicite et non sur des cookies, la vérification d'origine est désactivée pour la démonstration ; à restreindre via `OriginPatterns` en production.
- **Rooms sans table d'adhésion** : conformément au besoin, toute room existante peut être rejointe par un utilisateur authentifié qui connaît son `id` ; il n'y a pas de notion d'adhésion persistée.
- **Erreurs** : erreurs métier sentinelles dans `domain` avec enveloppe (`errors.Is`), mapping vers les codes HTTP dans `httpx`, wrapping `fmt.Errorf("...: %w", err)` et aucun `panic` dans le code applicatif (le middleware `Recoverer` ne fait que récupérer d'éventuels panics). Les erreurs internes sont journalisées et remplacées par un `500` générique.
- **Pagination** : messages renvoyés du plus récent au plus ancien, `limit` par défaut 50 (max 100), curseur `before` au format RFC3339 et `next_before` fourni quand une page supplémentaire est probable.
- **Logs et rate limiting** : `slog` JSON en production, texte en développement ; le middleware de log n'enregistre pas la query string pour ne pas exposer les tokens WebSocket. `/auth/login` est limité par IP avec `golang.org/x/time/rate` (burst 5, 1 requête/s, réponse `429` avec `Retry-After`).
