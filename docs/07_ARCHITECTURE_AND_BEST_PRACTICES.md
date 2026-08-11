# 07. Centralized Architecture Map & Best Practices

This document provides a single centralized map of the entire Ucode automation workspace, detailing where code is placed, how dependencies are upgraded, and where best practices, unit tests, and AI skills reside.

---

## 🗺️ Centralized System Architecture Map

```
ucode_automation/
├── backendchapter-main/                 # 📂 SOURCE CODE & TESTS REPOSITORY
│   ├── Makefile                        # Knative build & deploy commands
│   ├── .gitlab-ci.yml                  # CI/CD Knative pipeline
│   └── backendchapter-main/            # Go FaaS Root
│       ├── handle.go                   # HTTP Entrypoint & Router
│       ├── models/models.go            # FunctionRequest & parameters model
│       └── functions/                  # 🛠️ FaaS HANDLERS & UNIT TESTS
│           ├── functions.go            # Master Handler Registry (Handlers map)
│           ├── health.go & health_test.go
│           ├── products_crud.go        # Products CRUD Handlers (Create, GetList, GetSingle, Update, Delete)
│           ├── products_crud_test.go   # Products Unit Tests (100% PASS)
│           ├── orders_crud.go          # Orders CRUD Handlers
│           └── orders_crud_test.go     # Orders Unit Tests (100% PASS)
│
├── docs/                               # 📚 CENTRALIZED DOCUMENTATION SUITE
│   ├── ROADMAP.md                      # Master Journey Tracker & Sitemap
│   ├── 01_PROJECT_SETUP.md             # Workspace, v2/function API & Knative setup
│   ├── 02_DATABASE_SCHEMA.md           # PostgreSQL connection & system tables
│   ├── 03_METADATA_BASELINE.md          # Baseline snapshot (22 system tables)
│   ├── 04_TABLE_PROVISIONING_FLOW.md   # Dynamic API table/field provisioning & DB diffs
│   ├── 05_CRUD_AND_TESTING_GUIDE.md    # Go FaaS CRUD standards & errResp logging
│   ├── 06_CODE_GENERATION_GUIDE.md     # ucode_sdk cheat sheet & AI prompt templates
│   ├── 07_ARCHITECTURE_AND_BEST_PRACTICES.md # Centralized Map
│   └── 08_DEPLOYMENT_AND_TESTING_MODES.md # Production FaaS invocation specs & live test results
│
└── skills/                             # 🧠 AI AUTOMATION SKILLS
    └── ucode-faas-generator/
        └── SKILL.md                    # AI Prompt Rules for FaaS & Unit Tests
```

---

## 📦 Dependency Upgrade Standard (`ucode_sdk v1.0.9`)

> [!IMPORTANT]
> **Mandatory SDK Version Rule**:
> All Ucode serverless functions MUST use **`github.com/ucode-io/ucode_sdk v1.0.9`** or higher.
> If a template or project contains older versions (e.g. `v1.0.0`), run the following command inside the function root:
> ```bash
> go get github.com/ucode-io/ucode_sdk@v1.0.9
> go mod tidy
> ```

---

## ⭐️ Summary of Applied Best Practices

| Domain | File Location | Applied Best Practice |
| :--- | :--- | :--- |
| **Error Tracing** | `functions/*_crud.go` | Always capture the 3rd return value `errResp`. Log `errResp` via zerolog and return `errResp.Data` in error message. |
| **SDK Method Signatures** | `functions/*_crud.go` | Use `GetList().Pipelines()`, `Update().ExecSingle()`, `Delete().Single(id).Exec()`. |
| **Unit Testing** | `functions/*_crud_test.go` | Table-driven validation tests for nil requests, missing IDs, and required parameters. |
| **FaaS Registry** | `functions/functions.go` | Centralized map `Handlers = map[string]models.HandlerFunc` registered cleanly. |
| **AI Skills** | `skills/ucode-faas-generator/SKILL.md` | Reusable skill for AI agents to auto-generate handlers with unit tests. |
