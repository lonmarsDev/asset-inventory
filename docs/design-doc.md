# Solution Design Document — Asset Inventory System

**Author:** Seth Dev  
**Date:** June 18, 2026  
**Stack:** React · Go · MySQL · Docker

---

## 1. Overview

This system tracks company assets (laptops, monitors, phones, licenses, peripherals) through their lifecycle: registration, assignment to employees, and return. It provides a tamper-evident audit trail and search/reporting views for operations teams.

The architecture separates concerns into a React SPA, a Go REST API, and a MySQL database, orchestrated locally with Docker Compose.

---

## 2. Data model

### Entities

**employees**
- Represents people who can receive assets
- Key fields: `name`, `email` (unique), `department`

**assets**
- Canonical catalog record for each physical or logical asset
- Key fields: `asset_type`, `model`, `serial_number` (unique), `asset_tag` (unique), `status`, `condition`, `notes`
- Status enum: `available | assigned | maintenance | retired`
- Condition enum: `new | good | fair | poor`

**assignments**
- Links an asset to an employee for a period of time
- Open assignment: `returned_at IS NULL`
- Stores optional return condition and notes

**audit_logs**
- Append-only history of key actions
- Stores `entity_type`, `entity_id`, `action`, `actor`, `before_state`, `after_state` (JSON)
- Never updated or deleted in normal operation

### Relationships

```
employees 1??* assignments *??1 assets
assets 1??* audit_logs (via entity_type/id)
```

Only one open assignment per asset is enforced at the service layer and via transactional updates.

---

## 3. API design

Base path: `/api`

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Liveness probe |
| `/employees` | GET | List assignable employees |
| `/assets` | GET | Search/filter assets |
| `/assets` | POST | Register new asset |
| `/assets/:id` | GET | Asset detail + current assignee |
| `/assets/:id/assign` | POST | Assign available asset |
| `/assets/:id/return` | POST | Return assigned asset |
| `/audit` | GET | List audit entries (optional filters) |
| `/reports/summary` | GET | Counts by status/type + overdue |

### Request/response conventions

- JSON request/response bodies
- Validation errors ? `400`
- Not found ? `404`
- Invalid state transitions ? `409`
- Duplicate serial/tag ? `409`

---

## 4. Business rules

| Rule | Enforcement |
|------|-------------|
| New assets start as `available` | DB default + create handler |
| Cannot assign non-available asset | Service + DB transaction with row lock |
| Cannot return non-assigned asset | Service check + open assignment required |
| Return updates asset condition | Return handler writes condition to asset |
| Return sets status to `available` | Transactional update |
| Audit on create/assign/return | Service writes JSON before/after snapshots |
| Overdue = assigned > 90 days | Report query on open assignments |

**Stretch candidates (not yet implemented):**
- Role-based auth (admin vs read-only)
- Maintenance/retire workflows with audit
- Email notifications on overdue assignments

---

## 5. Architecture

```
???????????????     HTTP      ???????????????     SQL      ???????????????
?  React SPA  ? ????????????? ?   Go API    ? ???????????? ?   MySQL     ?
?  (Vite)     ? ????????????? ?   (Gin)     ? ???????????? ?             ?
???????????????               ???????????????              ???????????????
                                     ?
                              handlers ? service ? repository
```

**Layers (Go backend):**
- **handlers** — HTTP binding, status codes
- **service** — business rules, audit orchestration
- **repository** — SQL queries and transactions

**Frontend pages:**
- Assets (search, assign, return)
- Register
- Audit Trail
- Reports

---

## 6. Key trade-offs

| Decision | Rationale | Trade-off |
|----------|-----------|-----------|
| MySQL over SQLite | Matches brief; realistic enterprise DB | Requires Docker/service for local dev |
| Monolithic Go API | Faster to build and demo | Less scalable than microservices |
| Append-only audit JSON | Flexible schema for before/after | Harder to query than normalized audit columns |
| Prompt-based assign/return UI | Minimal scaffold for demo | Replace with modals/forms for production |
| No auth in v1 | Focus on core lifecycle + audit | Must add before real deployment |

---

## 7. Delivered vs planned

| Capability | Status | Notes |
|------------|--------|-------|
| Asset registration | ? Delivered | Form + API validation |
| Assignment | ? Delivered | Blocks invalid states |
| Return process | ? Delivered | Updates condition + availability |
| Audit trail | ? Delivered | JSON snapshots, append-only |
| Search & reporting | ? Delivered | Filters + summary dashboard |
| Auth / RBAC | ? Planned | Stretch |
| Deployed instance | ? Planned | Bonus deliverable |
| Automated tests | ? Planned | Service-layer unit tests next |

---

## 8. Security notes

- No real credentials in repo; Docker env vars for local DB only
- CORS restricted to frontend origin
- Input validation on API via Gin binding tags
- SQL uses parameterized queries throughout repository layer
