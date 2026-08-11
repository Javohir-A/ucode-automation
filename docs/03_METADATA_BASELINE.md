# 03. Metadata Engine Baseline Snapshot

This document records the exact row counts and metadata definitions in PostgreSQL prior to creating any user tables (`products`, `orders`).

---

## 📊 Initial Baseline Counts (22 System Tables)

| Metadata Table Slug | System Label | Baseline Count | Purpose |
| :--- | :--- | :--- | :--- |
| `table` | Таблица | **22** | Core definitions of system tables |
| `field` | Разрешение поля | **167** | Field definitions |
| `menu` | Меню | **8** | Navigation folders (`ROOT`, `Content`, `Settings`, `Data`, `Code`, `Files`, `Media`, `Users`) |
| `relation` | Связь | **24** | System foreign key relations |
| `role` | Роли | **1** | Default system role |
| `user` | Пользователи | **1** | Default admin user |
| `view` | Вид | **3** | System views |
| `layout` | Макет | **2** | System layouts |
| `section` | Секция | **24** | Layout sections |
| `tab` | Вкладка | **2** | Layout tabs |
| `function` | Функция | **2** | System serverless functions |
| `record_permission` | Разрешение | **12** | Table RBAC permissions |
| `field_permission` | Разрешение поля | **82** | Field RBAC permissions |
| `menu_permission` | Разрешение меню | **6** | Menu RBAC permissions |
| `view_permission` | Разрешение для вид | **3** | View RBAC permissions |
