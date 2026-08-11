# Ucode Project & System Tables Reference

## Overview
This document preserves the initial architecture, schema, system tables, and metadata structure of a newly created Ucode project.

> [!IMPORTANT]
> **Database Credentials Security Notice**:
> Database connection strings in Ucode are uniquely generated for each project and provided directly by your mentor or Backend Chapter lead.
> The connection details listed below are **SAMPLE / DEMO credentials** used only for reference and onboarding demonstrations. Do not commit actual production database credentials to version control. Always use environment variables (`DATABASE_URL` / `.env`) in real projects.

### Sample Database Credentials (Reference Only)
- **Sample Host**: `<POSTGRES_HOST>:<POSTGRES_PORT>`
- **Sample Database**: `<PROJECT_DATABASE_NAME>`
- **SSL Mode**: Disabled (`sslmode=disable`)

---

## 1. How a New Ucode Project is Created
When a new project is initialized in Ucode (`ucode.io`), Ucode provisions a dedicated PostgreSQL database and bootstraps default system metadata tables.

These system tables enable:
- **Authentication & RBAC**: Roles (`role`), Users (`user`), Persons (`person`), Permissions (`record_permission`, `field_permission`, `global_permission`, `action_permission`, `view_permission`).
- **Dynamic Schema Engine**: Table definitions (`table`), Field definitions (`field`), Relations (`relation`), Layouts (`layout`), Tabs (`tab`), Sections (`section`), Views (`view`).
- **System Integration**: Functions (`function`), Folders (`function_folder`), Custom Endpoints (`custom_endpoint`), Custom Events (`custom_event`), Language & Localization (`language`, `language_setting`), Files & Storage (`file`, `file_versions`).

---

## 2. Core System Tables Discovered

| Table Slug | System Label | Purpose |
| :--- | :--- | :--- |
| `table` | `Таблица` | Stores metadata definitions for all tables (slug, label, soft_delete, is_system, etc.). |
| `field` | `Разрешение поля` / `Поле` | Stores column/field definitions (slug, label, type, table_id, attributes). |
| `relation` | `Связь` | Defines relationships between tables (One-to-Many, Many-to-Many, Recursive). |
| `role` | `Роли` | User role definitions (Admin, Moderator, Cashier, Client, etc.). |
| `user` | `Пользователи` | System users, authentication credentials, and role associations. |
| `person` | `Person` | Employee/Client personal details mapped to user records. |
| `file` | `Файл` | File upload tracking and S3/storage references. |
| `function` | `Функция` | Registered serverless FaaS functions metadata. |
| `function_folder` | `Папка функций` | Organization of functions in Ucode admin. |
| `custom_endpoint` | `Кастомный эндпоинт` | REST endpoint mappings to functions. |
| `custom_event` | `Кастомное событие` | Event triggers (pre-create, post-update, etc.). |

---

## 3. How User Tables Are Provisioned
When a user creates a new table in the Ucode Admin UI:
1. A new entry is inserted into `"table"` with `is_system = false` and a unique `slug`.
2. Standard system fields (`guid`, `created_at`, `updated_at`) are automatically created in `"field"`.
3. Physical columns/tables or dynamic view columns are initialized in PostgreSQL.
4. Custom Go functions query these tables using `ucodeSdk.Items("your_table_slug")`.
