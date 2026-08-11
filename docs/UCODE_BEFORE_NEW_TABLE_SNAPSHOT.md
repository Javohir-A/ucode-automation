# Ucode Metadata Baseline Snapshot (Before New Table Creation)

> [!NOTE]
> This document captures the exact baseline state of all Ucode system metadata tables prior to creating any new user tables or menu items.

---

## 📊 Summary of Baseline Metadata Counts

| Table Slug | System Label | Baseline Row Count | Purpose / Description |
| :--- | :--- | :--- | :--- |
| `table` | Таблица | **22** | Core definitions of all registered tables |
| `field` | Разрешение поля / Поле | **167** | All column/field definitions |
| `menu` | Меню | **8** | Root navigation folders & menu items |
| `relation` | Связь | **24** | Relationships between tables |
| `role` | Роли | **1** | System roles |
| `user` | Пользователи | **1** | Registered users |
| `person` | Person | **0** | Person records |
| `view` | Вид | **3** | Views definitions |
| `layout` | Макет | **2** | UI Form layouts |
| `section` | Секция | **24** | Form layout sections |
| `tab` | Вкладка | **2** | Form layout tabs |
| `file` | Файл | **0** | File attachments |
| `function` | Функция | **2** | Native serverless functions |
| `global_permission` | Разрешение настройки | **1** | Global RBAC settings |
| `record_permission` | Разрешение | **12** | Table-level record permissions |
| `field_permission` | Разрешение поля | **82** | Field-level permissions |
| `menu_permission` | Разрешение меню | **6** | Menu navigation permissions |
| `view_permission` | Разрешение для вид | **3** | View permissions |
| `action_permission` | Разрешение на действие | **0** | Custom action permissions |
| `view_relation_permission` | Разрешение для связь | **1** | Relation permissions |
| `custom_permission` | Кастомное разрешение | **0** | Custom permissions |
| `automatic_filter` | Автоматический фильтр | **0** | Auto-filter rules |

---

## 📋 1. Baseline Tables (`"table"` - 22 Rows)

| # | GUID | Table Slug | System Label | Is System? | Soft Delete? |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | `5af2bfb2-6880-42ad-80c8-690e24a2523e` | `action_permission` | Разрешение на действие | `true` | `false` |
| 2 | `4c1f5c95-1528-4462-8d8c-cd377c23f7f7` | `automatic_filter` | Автоматический фильтр | `true` | `false` |
| 3 | `53edfff0-2a31-4c73-b230-06a134afa50b` | `client_platform` | Клиент платформа | `true` | `false` |
| 4 | `ed3bf0d9-40a3-4b79-beb4-52506aa0b5ea` | `client_type` | Тип клиентов | `true` | `false` |
| 5 | `0ade55f8-c84d-42b7-867f-6418e1314e28` | `connections` | Связь | `true` | `false` |
| 6 | `c2f225b6-b6d9-4201-aa25-e648a4c1ff29` | `custom_error_message` | Custom Error | `true` | `false` |
| 7 | `961a3201-65a4-452a-a8e1-7c7ba137789c` | `field_permission` | Разрешение поля | `true` | `false` |
| 8 | `b1896ed7-ba00-46ae-ae53-b424d2233589` | `file` | Файл | `true` | `false` |
| 9 | `1b066143-9aad-4b28-bd34-0032709e463b` | `global_permission` | Разрешение для настройки | `true` | `false` |
| 10 | `d267203c-1c23-4663-a721-7a845d4b98ad` | `language_setting` | Языки | `true` | `false` |
| 11 | `08a391b2-1c78-4f3e-b84a-9d745e7d528f` | `menu_permission` | Разрешение для меню | `true` | `false` |
| 12 | `c1669d87-332c-41ee-84ac-9fb2ac9efdd5` | `person` | Person | `true` | `false` |
| 13 | `373e9aae-315b-456f-8ec3-0851cad46fbf` | `project` | Проект | `true` | `false` |
| 14 | `25698624-5491-4c39-99ec-aed2eaf07b97` | `record_permission` | Разрешение | `true` | `false` |
| 15 | `1ab7fadc-1f2b-4934-879d-4e99772526ad` | `role` | Роли | `true` | `false` |
| 16 | `c5ef7f8f-f76b-4cb8-afd9-387f45d88a83` | `sms_template` | SMS Template | `true` | `false` |
| 17 | `08972256-30fb-4d75-b8cf-940d8c4fc8ac` | `template` | Шаблон | `true` | `false` |
| 18 | `5db33db7-4524-4414-b65a-b6b8e5bba345` | `test_login` | Логин таблица | `true` | `false` |
| 19 | `bba3dddc-5f20-449c-8ec8-37bef283c766` | `timezone_setting` | Часовые пояса | `true` | `false` |
| 20 | `2546e042-af2f-4cef-be7c-834e6bde951c` | `user` | Пользователи | `true` | `false` |
| 21 | `65a7936b-f3db-4401-afef-8eee77b68da3` | `view_permission` | Разрешение для вид | `true` | `false` |
| 22 | `074fcb3b-038d-483d-b390-ca69490fc4c3` | `view_relation_permission` | Разрешение для связь | `true` | `false` |

---

## 📁 2. Baseline Navigation Folders (`"menu"` - 8 Rows)

| # | GUID | Menu Label | Type | Table ID | Parent ID |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | `c57eedc3-a954-4262-a0af-376c65b5a284` | **ROOT** | `FOLDER` | *(None)* | *(None)* |
| 2 | `c57eedc3-a954-4262-a0af-376c65b5a282` | **Content** | `FOLDER` | *(None)* | `c57eedc3-a954-4262-a0af-376c65b5a284` (ROOT) |
| 3 | `c57eedc3-a954-4262-a0af-376c65b5a280` | **Settings** | `FOLDER` | *(None)* | `c57eedc3-a954-4262-a0af-376c65b5a284` (ROOT) |
| 4 | `d1b3b349-4200-4ba9-8d06-70299795d5e6` | **Data** | `FOLDER` | *(None)* | `c57eedc3-a954-4262-a0af-376c65b5a280` (Settings) |
| 5 | `f7d1fa7d-b857-4a24-a18c-402345f65df8` | **Code** | `FOLDER` | *(None)* | `c57eedc3-a954-4262-a0af-376c65b5a280` (Settings) |
| 6 | `8a6f913a-e3d4-4b73-9fc0-c942f343d0b9` | **Files** | `FOLDER` | *(None)* | `c57eedc3-a954-4262-a0af-376c65b5a284` (ROOT) |
| 7 | `f4089a64-4f6f-4604-a57a-b1c99f4d16a8` | **Media** | `MINIO_FOLDER` | *(None)* | `8a6f913a-e3d4-4b73-9fc0-c942f343d0b9` (Files) |
| 8 | `9e988322-cffd-484c-9ed6-460d8701551b` | **Users** | `FOLDER` | *(None)* | `c57eedc3-a954-4262-a0af-376c65b5a284` (ROOT) |

---

## 🔄 Cascading Effects When You Create a New Table in Ucode
When a new table is created in Ucode (via UI or API):
1. **`table`**: Adds 1 row with `slug`, `label`, `is_system = false`.
2. **`field`**: Adds default fields (`guid`, `created_at`, `updated_at`, `created_by`, `updated_by`, etc.).
3. **`menu`**: Adds 1 new navigation item pointing to `table_id`.
4. **`layout` / `section` / `tab` / `view`**: Generates form layouts & default views.
5. **Permissions**: Creates matching rows in `record_permission`, `field_permission`, `menu_permission`, and `view_permission`.
