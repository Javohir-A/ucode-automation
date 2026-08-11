# Ucode Project & FaaS Automation Roadmap

> [!NOTE]
> Master roadmap tracking our development journey, database schema evolution, Ucode FaaS function implementations, and automated unit testing suite.

---

## 📍 Project Journey & Milestones

```mermaid
flowchart TD
    M1["Milestone 1: Environment & Project Setup (Completed)"] --> M2["Milestone 2: Metadata & Database Baseline Scan (Completed)"]
    M2 --> M3["Milestone 3: Dynamic Table Provisioning via API (Completed)"]
    M3 --> M4["Milestone 4: Field Definition & Multilanguage Schema (Completed)"]
    M4 --> M5["Milestone 5: Go FaaS CRUD Handlers & errResp Logging (Completed)"]
    M5 --> M6["Milestone 6: Production FaaS Deployment & Live API Testing (Completed)"]
    M6 --> M7["Milestone 7: Repository-Driven AI Automation Runbook (Completed)"]
```

---

## 📊 Milestone Overview

| # | Milestone Name | Status | Key Deliverables & Documentation |
| :--- | :--- | :--- | :--- |
| **01** | **Project & Repository Setup** | ✅ Completed | Cloned `backendchapter-main`, Knative function scaffold (`make gen-function`), VS Code workspace setup. ([Docs](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/01_PROJECT_SETUP.md)) |
| **02** | **Database Schema Baseline Scan** | ✅ Completed | Connected to PostgreSQL (`postgresql01.u-code.io:30032`), scanned 22 system metadata tables. ([Docs](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/02_DATABASE_SCHEMA.md) & [Baseline](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/03_METADATA_BASELINE.md)) |
| **03** | **API Table Provisioning & Cascading Scan** | ✅ Completed | Created `products` & `orders` tables via Ucode Admin API. Verified cascading metadata inserts in `table`, `field`, `menu`, `view`, `layout`, and permissions. ([Docs](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/04_TABLE_PROVISIONING_FLOW.md)) |
| **04** | **Field Definition & Multilanguage Schema** | ✅ Completed | Created `Name` (multilanguage) and `Price` (`FLOAT`) on `products`. Documented UI `view` and `section` array mutations. ([Docs](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/04_TABLE_PROVISIONING_FLOW.md)) |
| **05** | **Go FaaS CRUD Handlers** | ✅ Completed | Implemented full Go CRUD handlers for `products` and `orders` using `ucode_sdk v1.0.9` in `backendchapter-main`. Enforced `errResp` tracing. ([Docs](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/05_CRUD_AND_TESTING_GUIDE.md)) |
| **06** | **Production FaaS Deployment & Live API Testing** | ✅ Completed | Deployed function to production via GitLab CI/CD. Tested all 3 invocation modes (Bearer Token, API-Key, Public `is_public = true`). ([Docs](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/08_DEPLOYMENT_AND_TESTING_MODES.md)) |
| **07** | **Repository-Driven AI Automation** | ✅ Completed | Required official Ucode source clones, fresh user-provided token preflight, read-before-write safeguards, in-place table updates, and post-mutation verification. ([Docs](./10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md)) |

---

## 📚 Centralized Documentation Sitemap

1. 📌 [ROADMAP.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/ROADMAP.md) – Master journey tracker & milestones.
2. 📄 [01_PROJECT_SETUP.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/01_PROJECT_SETUP.md) – Workspace structure, Knative function scaffold, and `v2/function` API creation spec.
3. 📄 [02_DATABASE_SCHEMA.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/02_DATABASE_SCHEMA.md) – PostgreSQL schema & Ucode metadata architecture.
4. 📄 [03_METADATA_BASELINE.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/03_METADATA_BASELINE.md) – Baseline metadata row snapshot.
5. 📄 [04_TABLE_PROVISIONING_FLOW.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/04_TABLE_PROVISIONING_FLOW.md) – Table & field provisioning API flow and database diff.
6. 📄 [05_CRUD_AND_TESTING_GUIDE.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/05_CRUD_AND_TESTING_GUIDE.md) – Go FaaS CRUD handler & unit testing standards.
7. 📄 [06_CODE_GENERATION_GUIDE.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/06_CODE_GENERATION_GUIDE.md) – `ucode_sdk` code generation cheat sheet & AI prompt templates.
8. 📄 [07_ARCHITECTURE_AND_BEST_PRACTICES.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/07_ARCHITECTURE_AND_BEST_PRACTICES.md) – Centralized architecture map, SDK v1.0.9 rule, and best practices.
9. 📄 [08_DEPLOYMENT_AND_TESTING_MODES.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/08_DEPLOYMENT_AND_TESTING_MODES.md) – Specifications, Chi Router payment service endpoints (`payment-service`), and live test results for all 5 FaaS invocation modes.
10. 📄 [09_UCODE_AUTH_SERVICE_SPEC.md](file:///Users/udevs/go/src/gitlab.com/udevs/ucode_automation/docs/09_UCODE_AUTH_SERVICE_SPEC.md) – Ucode Auth Service specifications (`auth_service` DB), login strategies (`api.auth.u-code.io`), bcrypt password hashing, SMS OTP verification, and Go FaaS authorization patterns.
11. 📄 [10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md](./10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md) – Mandatory official-repository bootstrap, token preflight, source-first API discovery, mutation safeguards, and login-table configuration.
