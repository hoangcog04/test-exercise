# Dana Map

## Cách chạy project

### Backend (Go + Gin)

1. Tạo `be/.env` với: `REDIS_HOST`, `POSTGRES_HOST`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_PORT`.
2. Chạy:

```powershell
cd be
go mod download
go run ./cmd/server/main.go
```

Backend chạy tại `http://localhost:8080`.

### Frontend (React + Vite)

1. Tạo `fe/.env` với `VITE_API_URL=http://localhost:8080`.
2. Chạy:

```powershell
cd fe
npm ci
npm run dev
```

Mở trình duyệt theo URL Vite cung cấp.

## Mô tả kiến trúc hệ thống

- `fe/`: React + Vite + React Router + Leaflet (map, gọi API tuyến và lịch sử).
- `be/`: Go + Gin — `POST /api/v1/routes` (tính tuyến), `GET /api/v1/routes/history` (lịch sử, có `page`/`limit` và `ordering` trên các trường cho phép).
- `be/pkg/adapter`: HTTP client gọi OSRM; có retry khi lỗi tạm thời (429, 5xx).
- Postgres (Gorm): lưu `RouteHistory`.
- Redis: rate limit cho request tạo tuyến.

## Routing engine/service đã sử dụng

- OSRM (`router.project-osrm.org`), profile `car`.

## Redis được dùng để làm gì?

- Rate limit cho `POST /api/v1/routes`.
- `REDIS_HOST` (port 6379).
