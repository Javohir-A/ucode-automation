# 02. Database Schema & Connection Guide

> [!IMPORTANT]
> **Database Credentials Security Notice**:
> Database connection strings in Ucode are uniquely generated for each project and provided directly by your mentor or Backend Chapter lead.
> The connection details listed below are **SAMPLE / DEMO credentials** used only for reference and onboarding demonstrations. Do not commit actual production database credentials to version control. Always use environment variables (`DATABASE_URL` / `.env`) in real projects.

---

## 🔌 PostgreSQL Sample Connection Details

- **Sample Host**: `<POSTGRES_HOST>:<POSTGRES_PORT>`
- **Sample Database**: `<PROJECT_DATABASE_NAME>`
- **SSL Mode**: Disabled (`sslmode=disable`)

---

## 🏛️ Ucode Dynamic Metadata Architecture

When a project is created in Ucode, the platform bootstraps 22 system tables in PostgreSQL:

1. **Schema Engine**: `"table"` (Table definitions), `"field"` (Column definitions), `"relation"` (Foreign keys & relations), `"view"` (Table & Form views), `"layout"` (Form UI layouts), `"section"` (Layout sections), `"tab"` (Form tabs).
2. **RBAC & Security**: `"role"` (Roles), `"user"` (Users), `"person"` (Person details), `"global_permission"`, `"record_permission"`, `"field_permission"`, `"menu_permission"`, `"view_permission"`.
3. **Navigation & System**: `"menu"` (Admin sidebar folders), `"function"` (Registered FaaS functions), `"file"` (Media/Storage).
