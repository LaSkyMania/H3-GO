# H3-Travel API
API backend en Go (Gin + GORM + PostgreSQL) pour gérer un catalogue de voyages et commandes.


## Prérequis
- Go 1.20+
- Docker & docker-compose (optionnel)
- Make (optionnel)


## Installation (local)
1. Copier `.env.example` -> `.env` et compléter.
2. `go mod tidy`
3. Lancer Postgres (docker-compose fourni) : `docker-compose up -d`
4. Lancer l'application : `go run main.go`


## Endpoints (exemples cURL)
- Signup (user):
```bash
curl -X POST http://localhost:8080/api/auth/signup -H "Content-Type: application/json" -d '{"email":"user@example.com","password":"Passw0rd"}'
```
- Login:
```bash
curl -X POST http://localhost:8080/api/auth/login -H "Content-Type: application/json" -d '{"email":"user@example.com","password":"Passw0rd"}'
```
- Create voyage (admin):
```bash
curl -X POST http://localhost:8080/api/admin/trips -H "Authorization: Bearer <jwt>" -H "X-ADMIN-KEY: <key>" -H "Content-Type: application/json" -d '{"title":"Paris Break","description":"2 nights in Paris","price":199.99,"stock":10,"active":true}'
```
- Create order (user):
```bash
curl -X POST http://localhost:8080/api/orders -H "Authorization: Bearer <jwt>" -H "Content-Type: application/json" -d '{"trip_id":1,"quantity":2,"card_number":"4242424242424242"}'
```
- List orders:
```bash
curl -X GET http://localhost:8080/api/orders -H "Authorization: Bearer <jwt>" -H "Content-Type: application/json"
```

## Tests unitaires
```bash
go test ./...
```