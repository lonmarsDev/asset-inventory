# Asset Inventory System

Enterprise asset tracking app for the 77GSI Cursor capstone. Tracks laptops, monitors, phones, licenses, and peripherals through registration, assignment, return, audit trail, and reporting.

## Stack

| Layer | Technology |
|-------|------------|
| Frontend | React 18 + TypeScript + Vite |
| Backend | Go 1.22 + Gin |
| Database | MySQL 8.4 |
| Local run | Docker Compose |

## Quick start (Docker)

```bash
cd asset-inventory
docker compose up --build
```

Services:

| Service | URL |
|---------|-----|
| Web UI | http://localhost:5173 |
| API | http://localhost:8080 |
| MySQL | localhost:3306 |

Seed data loads automatically on first MySQL startup.

### Test accounts / seed data

**Employees**

| ID | Name | Email |
|----|------|-------|
| 1 | Alex Rivera | alex.rivera@example.com |
| 2 | Jordan Lee | jordan.lee@example.com |
| 3 | Sam Patel | sam.patel@example.com |
| 4 | Taylor Kim | taylor.kim@example.com |

**Sample assets**: AT-1001 (available laptop), AT-3001 (assigned phone), AT-4001 (assigned license), AT-5001 (maintenance peripheral).

Default actor for audit entries: `admin@example.com`

## Local development (without Docker)

### Prerequisites

- Go 1.22+
- Node.js 20+
- MySQL 8.4 running locally

### Database setup

```bash
mysql -u root -p < backend/migrations/001_init.sql
mysql -u root -p asset_inventory < backend/migrations/002_seed.sql
```

### Backend

```bash
cd backend
export DB_HOST=localhost DB_USER=asset_user DB_PASSWORD=asset_password DB_NAME=asset_inventory
go run ./cmd/api
```

### Frontend

```bash
cd frontend
npm install
VITE_API_URL=http://localhost:8080 npm run dev
```

## API overview

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/health` | Health check |
| GET | `/api/employees` | List employees |
| GET | `/api/assets` | Search assets (`q`, `status`, `type`, `assignee`) |
| POST | `/api/assets` | Register asset |
| GET | `/api/assets/:id` | Get asset detail |
| POST | `/api/assets/:id/assign` | Assign to employee |
| POST | `/api/assets/:id/return` | Return asset |
| GET | `/api/audit` | Audit trail |
| GET | `/api/reports/summary` | Inventory summary |

## Business rules

- New assets start as **available**
- Only **available** assets can be assigned
- Only **assigned** assets can be returned
- Returns update asset condition and set status back to **available**
- All create / assign / return actions write an audit log entry

## Project layout

```
asset-inventory/
??? docker-compose.yml
??? docs/
?   ??? design-doc.md
?   ??? ai-build-journal.md
??? backend/
?   ??? cmd/api/main.go
?   ??? internal/
?   ??? migrations/
??? frontend/
    ??? src/
```

## Demo flow (for video)

1. **Register** a new asset on `/register`
2. **Assign** it from the Assets page (use employee ID from table)
3. **Return** the asset and record condition
4. Show **Audit Trail** entries for the asset
5. Open **Reports** for summary counts

## Docs

- [Solution design doc](docs/design-doc.md)
- [AI build journal template](docs/ai-build-journal.md)
