# 04. Table & Field Provisioning Flow & Cascading Diff Analysis

This document details the step-by-step process of creating custom tables (`products`, `orders`), enriching fields (`sku`, `description`, `stock_quantity`, `is_active`, `order_number`, `total_amount`, `status`) via the Ucode Admin API, and analyzing the database metadata diffs.

> [!WARNING]
> The examples below are not a substitute for inspecting the current official
> frontend and gateway implementations. Complete the source and token preflight
> in [10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md](./10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md)
> before using them against a live project. Never create Ucode system tables.

---

## 🛠️ 1. Table Creation API Request Format (`v1/table`)

```bash
curl --url 'https://api.admin.u-code.io/v1/table?project-id=<PROJECT_ID>' \
  -H 'Authorization: Bearer <JWT_TOKEN>' \
  -H 'Content-Type: application/json' \
  -H 'environment-id: <ENVIRONMENT_ID>' \
  -H 'resource-id: 78f3641a-76be-456e-8c71-7e33086293f7' \
  --data-raw '{
    "show_in_menu": true,
    "fields": [],
    "menu_id": "<MENU_ID>",
    "label": "Products",
    "slug": "products"
  }'
```

Before sending the request, confirm from the current gateway route whether the
operation requires `project-id`, `project_id`, or both. Always send the exact
`environment-id` and `resource-id` supplied for the target project.

For existing tables, use the official in-place update operation and preserve
the full current table state. Do not delete and recreate a table to change its
label, folder, menu visibility, authentication settings, or other metadata.

---

## 🛠️ 2. Enriched Field Specifications Created via API (`v2/fields/[table_slug]`)

### A. `products` Table Fields
| Field Slug | Data Type | Label | Description |
| :--- | :--- | :--- | :--- |
| `guid` | `UUID` | ID | Auto-generated primary key |
| `name_ru` | `SINGLE_LINE` | Name | Russian localized name (multilanguage) |
| `name_en` | `SINGLE_LINE` | Name | English localized name (multilanguage) |
| `price` | `FLOAT` | Price | Numeric product price |
| `sku` | `SINGLE_LINE` | SKU | Stock Keeping Unit code |
| `description` | `MULTI_LINE` | Description | Detailed text description |
| `stock_quantity` | `NUMBER` | Stock Quantity | Warehouse inventory count |
| `is_active` | `SWITCH` | Is Active | Active status toggle |

### B. `orders` Table Fields
| Field Slug | Data Type | Label | Description |
| :--- | :--- | :--- | :--- |
| `guid` | `UUID` | ID | Auto-generated primary key |
| `order_number` | `SINGLE_LINE` | Order Number | Unique order code (e.g. `ORD-1001`) |
| `total_amount` | `FLOAT` | Total Amount | Order total monetary value |
| `status` | `SINGLE_LINE` | Status | Order fulfillment status (`pending`, `completed`) |

---

## 📈 Cumulative Database Metadata Progression

| Metadata Table Slug | System Label | Initial Baseline | After Tables | After All Field Enrichments | Total Added |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`table`** | Таблица | 22 | 24 | **24** | **+2** (`products`, `orders`) |
| **`field`** | Поле | 167 | 169 | **179** | **+12** total fields created |
| **`menu`** | Меню | 8 | 10 | **10** | **+2** (`Products`, `Orders`) |
| **`field_permission`** | Разрешение поля | 82 | 82 | **92** | **+10** field permissions created |
