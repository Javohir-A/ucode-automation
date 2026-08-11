# Ucode Cascading Effects & Schema Snapshot (Products & Orders Tables)

> [!NOTE]
> This document logs the exact metadata rows created across the Ucode engine when both `products` and `orders` tables were created via Ucode Admin API.

---

## 📊 Summary of Metadata Row Count Progress

| Metadata Table Slug | System Label | Initial Baseline | After `products` | After `orders` | Cumulative Change |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `table` | Таблица | 22 | 23 | **24** | **+2** (`products`, `orders`) |
| `field` | Поле | 167 | 168 | **169** | **+2** (`products.guid`, `orders.guid`) |
| `menu` | Меню | 8 | 9 | **10** | **+2** (`Products`, `Orders`) |
| `view` | Вид | 3 | 5 | **7** | **+4** (Table & Form views for both) |
| `layout` | Макет | 2 | 3 | **4** | **+2** (Form layouts for both) |
| `section` | Секция | 24 | 25 | **26** | **+2** (`Summary` sections for both) |
| `tab` | Вкладка | 2 | 3 | **4** | **+2** (Tabs for both) |

---

## 🔍 Newly Provisioned `orders` Table Metadata

### 1. `table` Entry
- **ID**: `d0b382bc-7bee-4936-b13f-3dc26b84f9c2`
- **Slug**: `orders`
- **Label**: `Orders`
- **Is System**: `false`
- **Show in Menu**: `true`

### 2. `field` Entry
- **ID**: `1dc0bc63-75c4-426a-97aa-65ce1287980d`
- **Slug**: `guid`
- **Label**: `ID`
- **Type**: `UUID`
- **Default**: `uuid_generate_v4()`

### 3. `menu` Entry
- **ID**: `d55b292a-a954-44cf-9fd7-3ed6fb921344`
- **Label**: `Orders`
- **Type**: `TABLE`
- **Table ID**: `d0b382bc-7bee-4936-b13f-3dc26b84f9c2`
- **Parent ID**: `c57eedc3-a954-4262-a0af-376c65b5a284` (`ROOT`)
