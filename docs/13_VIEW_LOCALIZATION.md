# 13. View Localization

Use this runbook when renaming a Ucode view in multiple UI languages. Prefer
the current official Admin API discovered from frontend and gateway source.
Direct PostgreSQL repair requires explicit user authorization and the database
access context required by `01_PROJECT_SETUP.md`.

## Current localization model

Current view-tab components first read:

```text
view.attributes["name_" + i18n.language]
```

The standard four-language mapping is:

| Language | Attribute key |
| --- | --- |
| English | `name_en` |
| Russian | `name_ru` |
| Uzbek Latin | `name_uz` |
| Uzbek Cyrillic | `name_cyr` |

The deployed `view` table may also have scalar `name`, `name_en`, and `name_uz`
columns. Inspect the schema before use. These fallback columns do not replace
the JSON localization keys consumed by the current UI.

## Safe database procedure

1. In a read-only transaction, select the exact active view by immutable view
   ID and verify its `menu_id`, `table_slug`, type, and complete `attributes`.
2. Capture the before-state and check the deployed `view` schema.
3. In one write transaction, constrain the update by view ID, menu ID, table
   slug, and `deleted_at IS NULL`.
4. Merge localized keys into the existing JSON; never replace the full object:

```sql
UPDATE view
SET attributes = COALESCE(attributes, '{}'::jsonb) || jsonb_build_object(
      'name_en',  <ENGLISH_NAME>,
      'name_ru',  <RUSSIAN_NAME>,
      'name_uz',  <UZBEK_LATIN_NAME>,
      'name_cyr', <UZBEK_CYRILLIC_NAME>
    ),
    updated_at = NOW()
WHERE id = <VIEW_ID>
  AND menu_id = <MENU_ID>
  AND table_slug = <TABLE_SLUG>
  AND deleted_at IS NULL
RETURNING id, menu_id, table_slug, attributes, updated_at;
```

5. Keep scalar fallback columns consistent when they exist and the deployed
   source confirms their meaning. Require exactly one returned row.
6. After commit, use a new read-only transaction to re-read all four JSON keys,
   the menu/table association, and active state.
7. Fetch a fresh views response and verify each required UI language. One
   language appearing correctly does not prove the other three.

Use SQL parameters or `psql` variables for values. Never store credentials or
customer-specific IDs in this repository.
