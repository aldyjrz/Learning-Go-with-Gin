# Belajar GO dan GIN

Backend API untuk aplikasi portfolio sederhana yang dibangun menggunakan Go, Gin, dan GORM.

## Summary

Project ini adalah bahan saya untuk mempelajari membangun backend menggunakan Go dengan Framework GIN. menggunakan:

- Go 1.26
- Gin Web Framework
- GORM ORM
- MySQL
- Docker untuk containerization

## Struktur Project

- `cmd/server/main.go` - entrypoint server
- `config/database.go` - koneksi database MySQL
- `internal/handler` - handler HTTP
- `internal/repository` - query database
- `internal/usecase` - business logic
- `internal/routes` - definisi route API
- `internal/entity` - model data
- `Dockerfile` - build image Go
- `.dockerignore` - ignore files saat build docker

## Req

- Go 1.26
- Docker (opsional)
- MySQL

## Konfigurasi Environment

Salin `.env.example` menjadi `.env` dan sesuaikan nilai:

```env
APP_NAME=Portfolio Backend
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=portofolio_db
JWT_SECRET=supersecret
```

## Menjalankan Secara Lokal

1. Masuk ke folder backend:
   ```bash
   cd c:\Project\porto-go\backend
   ```
2. Install dependency dan jalankan server:
   ```bash
   go mod download
   go run cmd/server/main.go
   ```
3. Server akan berjalan di `http://localhost:8080`

## API Endpoints

### GET /api/profile

Mengambil data profil.

Response contoh:

```json
{
  "success": true,
  "data": {
    "id": "1",
    "full_name": "Nama",
    "title": "Title",
    "location": "Location",
    "about": "About",
    "github_url": "https://github.com/...",
    "linkedin_url": "https://linkedin.com/...",
    "email": "email@example.com",
    "phone": "0812..."
  }
}
```

### PUT /api/profile/:id

UPDATE profil berdasarkan `id` path parameter.

Parameter must be using valid entity
 `full_name`, `title`, `location`, `about`, `github_url`, `linkedin_url`, `email`, `phone`.

Example:

```json
{
  "full_name": "Nama Baru",
  "title": "Fullstack Developer",
  "email": "new@example.com"
}
```
 

## Docker

### Build image

```bash
cd c:\Project\porto-go\backend
docker build -t porto-backend .
```

### Run container

```bash
docker run -p 8080:8080 --env-file .env porto-backend
```
 
## Catatan

- `config/database.go` using MySQL and read the config from env .
- `cmd/server/main.go` create handler and routes for API 
