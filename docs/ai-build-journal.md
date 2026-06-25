# AI Build Journal — Asset Inventory System

**Author:** Seth Dev  
**Project:** 77GSI Cursor Capstone — Asset Inventory  
**Stack:** React · Go · MySQL · Docker  
**Period:** June 15 – June 25, 2026

> Log this live as you build. Reconstructing it at the end is painful.

---

## 1. Session log

| Date | Focus | Agent/tool | Outcome |
|------|-------|------------|---------|
| 2026-06-15 | Kickoff review | Manual | Captured capstone brief from Zoom screenshots |
| 2026-06-18 | Initial scaffold | Cursor Agent | React + Go + MySQL + Docker project structure |
| | | | |
| | | | |

---

## 2. Prompts & specs that worked

### Prompt 1 — Stack constraint

```
Help scaffold the app using React, Golang, MySQL, Docker for local run.
Include design doc and AI build journal template from the capstone brief.
```

**Why it worked:** Explicit stack + deliverables list prevented wrong framework choices (Next.js was initially started, then corrected).

**Output used:** Project structure, docker-compose, docs templates.

---

### Prompt 2 — *(add your next effective prompt)*

```
(paste prompt here)
```

**Why it worked:**

**Output used:**

---

## 3. Prompt that did NOT work well

### Prompt — *(example)*

```
Build the entire app in one shot with auth, email notifications, and Kubernetes deploy.
```

**What went wrong:** Scope too large; agent made assumptions about infra not in the brief.

**Fix / retry:**

```
Scaffold core lifecycle only: register, assign, return, audit, search/report.
Use React + Go + MySQL + Docker. Defer auth to stretch goal.
```

---

## 4. Custom rules & context used

| Rule / context | Purpose |
|----------------|---------|
| Capstone brief (5 core capabilities) | Scope guardrail |
| `React + Go + MySQL + Docker` | Stack lock-in |
| | |

**Cursor rules files (if any):**

- `.cursor/rules/` — *(list files and what they enforce)*

---

## 5. Where the agent helped

| Area | How agent helped | What I verified manually |
|------|------------------|--------------------------|
| Project scaffolding | Generated folder layout, docker-compose, migrations | Checked SQL schema matches domain model |
| Go API structure | handlers ? service ? repository pattern | Traced assign/return state transitions |
| React pages | Basic CRUD UI for demo flow | Tested against seed data employee IDs |
| Design doc draft | Structured trade-offs and API table | Edited for accuracy before submission |

---

## 6. Where the agent struggled / hallucinated

| Issue | Symptom | Resolution |
|-------|---------|------------|
| Wrong initial stack | Started Next.js before stack was specified | Stopped and restarted with explicit constraints |
| | | |

---

## 7. Decisions I owned (not the agent)

- Chose append-only JSON audit logs vs normalized audit columns
- Defined overdue threshold as 90 days for reporting
- Deferred authentication to stretch scope
- Selected Gin over chi/echo for familiarity

---

## 8. Demo script checklist (5–7 min video)

- [ ] Register new asset (`/register`)
- [ ] Assign to employee (show employee ID table)
- [ ] Return asset with condition update
- [ ] Show audit trail entries
- [ ] Show reports summary
- [ ] Brief Cursor workflow tour (prompt ? review ? run)

---

## 9. Final reflection

**What I'd do differently:**

**What I'd keep:**

**Estimated agent vs manual effort split:** ___% agent / ___% manual review & decisions
