# 12. Permission Database Verification and Exact Repair

Use this runbook only when the user explicitly authorizes direct PostgreSQL
permission verification or repair and supplies the complete access context
required by `01_PROJECT_SETUP.md`. Normal permission automation should use the
current official Ucode API discovered from source.

This procedure exists because a UI can display a success notification or
cached form state even when the expected project-database row did not change.
Database verification strengthens persistence assurance; it does not replace
negative runtime API tests.

## 1. Required assurance model

Treat these as separate claims:

| Claim | Required evidence |
| --- | --- |
| Correct target | Project, environment, resource, client type, role ID, table slug, and field IDs resolved from current sources and live reads. |
| Persisted configuration | Exact permission rows re-read from PostgreSQL in a new read-only transaction. |
| UI behavior | Fresh role/session load shows the expected visible/editable state. |
| Generated API enforcement | Direct allowed and denied requests using tokens for the intended roles. |
| Custom API/FaaS enforcement | Code inspection plus direct tests of every relevant function method. |

Never report “fully enforced” from database state alone. A database row proves
stored configuration, not that every gateway, aggregation path, cache, custom
function, or API-key invocation consumes it.

## 2. Resolve immutable identities

Build a current/desired matrix before mutation:

| Resource | Required immutable identity |
| --- | --- |
| Role | `role.guid`, plus `client_type_id`; verify name, active status, and `deleted_at`. |
| Table | `table.slug` and `table.id`. |
| Field | `field.id` and `field.slug`; join `relation` for lookup fields. |
| Field permission | `field_permission.guid`, `role_id`, `table_slug`, and `field_id`. |

Display labels are not identifiers. Two relations can have the same generated
label, for example `FROM <table> TO <related_table>`. Do not select permission
rows by label or modal row number. Resolve the displayed column to its field ID
from the current table/view response or the rendered column metadata, then join
that ID to `field` and `field_permission`.

For relation fields, verify at least:

```sql
SELECT
    f.id,
    f.slug,
    f.label,
    f.relation_id,
    r.table_from,
    r.table_to,
    r.field_from,
    r.field_to,
    r.editable,
    f.deleted_at
FROM field AS f
LEFT JOIN relation AS r ON r.id = f.relation_id
WHERE f.id IN (<FIELD_IDS>);
```

## 3. Read-only database preflight

Do not place a password or connection URI in a command, shell history, file,
environment file, transcript, or documentation. Use an interactive password
prompt or an approved secret manager. Disable the pager and begin read-only:

```sql
\pset pager off
BEGIN TRANSACTION READ ONLY;
```

Confirm the deployed schema instead of assuming column names:

```sql
SELECT table_name, column_name, data_type
FROM information_schema.columns
WHERE table_schema = 'public'
  AND table_name IN (
      'role',
      'record_permission',
      'field_permission',
      'action_permission',
      'menu_permission',
      'view_permission',
      'view_relation_permission',
      'global_permission',
      'custom_permission',
      'field',
      'relation',
      'table'
  )
ORDER BY table_name, ordinal_position;
```

Then snapshot the exact active rows. For field permissions:

```sql
SELECT
    fp.guid,
    fp.role_id,
    fp.table_slug,
    fp.field_id,
    f.slug AS field_slug,
    fp.view_permission,
    fp.edit_permission,
    fp.updated_at,
    fp.deleted_at
FROM field_permission AS fp
JOIN field AS f ON f.id = fp.field_id
WHERE fp.role_id = <ROLE_ID>
  AND fp.table_slug = <TABLE_SLUG>
  AND fp.field_id IN (<FIELD_IDS>)
ORDER BY fp.field_id, fp.deleted_at NULLS FIRST;
```

Check for duplicate active rows. Do not silently choose one if more than one
row has `deleted_at IS NULL` for the same role/table/field key.

## 4. Compare API, UI, and PostgreSQL

After an official API/UI mutation:

1. Wait for the mutation response, not only a toast.
2. Issue a fresh permission GET and avoid relying on form state.
3. Open a new read-only database transaction and re-read the exact rows.
4. Compare the immutable IDs and booleans with the desired matrix.
5. If API/UI and PostgreSQL disagree, stop normal automation and report the
   mismatch. Do not keep clicking Save or mutate neighboring rows.

A success toast can come from a parallel request, while the primary role
permission request failed or did not persist. Cached role switching is also
not a database verification method.

## 5. Exact database repair

Direct repair is a fallback, not the default. It requires explicit user
authorization, a captured before-state, and a fully resolved target.

Use one transaction and constrain every immutable key. Include the previous
value in the predicate so concurrent or unexpected state produces zero rows:

```sql
BEGIN;

UPDATE field_permission
SET
    edit_permission = false,
    updated_at = NOW()
WHERE guid = <PERMISSION_ROW_ID>
  AND role_id = <ROLE_ID>
  AND table_slug = <TABLE_SLUG>
  AND field_id = <FIELD_ID>
  AND deleted_at IS NULL
  AND edit_permission = true
RETURNING
    guid,
    role_id,
    table_slug,
    field_id,
    view_permission,
    edit_permission,
    updated_at;
```

Require exactly one returned row. If the count is zero or greater than one,
roll back and investigate. Inspect the returned row before committing:

```sql
COMMIT;
```

Never update by role name, field label, partial slug, broad `IN` list, or
modal/table position. Never modify system-table structure or delete/recreate a
permission row as a repair shortcut.

### Restricting resolved fields for every role

When the user explicitly requests a field restriction for **all roles**, first
resolve every field by immutable ID and snapshot all active permission rows.
Check that there is exactly one active row per `(role_id, table_slug, field_id)`
key. Preserve `view_permission` and update only rows that are still editable:

```sql
UPDATE field_permission
SET edit_permission = false,
    updated_at = NOW()
WHERE table_slug = <TABLE_SLUG>
  AND field_id IN (<RESOLVED_FIELD_IDS>)
  AND deleted_at IS NULL
  AND edit_permission = true
RETURNING guid, role_id, field_id, view_permission, edit_permission;
```

Before committing, require the returned count to equal the editable-row count
from the snapshot. In a new post-commit read-only transaction, require zero
active editable rows for every target field and confirm that visibility counts
and unrelated values did not change. “All roles” applies to all active
permission assignments, including roles that were already non-editable; it
does not authorize creating missing permission rows without a separately
verified platform rule for permission defaults.

## 6. Fresh post-commit verification

The verification must use a new transaction after commit:

```sql
BEGIN TRANSACTION READ ONLY;

SELECT
    fp.guid,
    fp.role_id,
    fp.table_slug,
    fp.field_id,
    f.slug AS field_slug,
    fp.view_permission,
    fp.edit_permission,
    fp.updated_at,
    fp.deleted_at
FROM field_permission AS fp
JOIN field AS f ON f.id = fp.field_id
WHERE fp.role_id = <ROLE_ID>
  AND fp.table_slug = <TABLE_SLUG>
  AND fp.field_id IN (<FIELD_IDS>)
  AND fp.deleted_at IS NULL
ORDER BY f.slug;

ROLLBACK;
```

Verify that unrelated permission values were preserved. Record the affected
row count and changed columns in the handoff without exposing credentials.

## 7. Runtime negative testing

Database and UI verification are not enough. Test through the direct data API
with a token whose verified `role_id`, `client_type_id`, project, and session
match the restricted principal.

For field-edit restrictions, cover both create and update paths because Ucode
may interpret `edit_permission` differently for each deployed version. Also
test bulk update, import, aggregation/pipeline writes, relation operations, and
custom functions that can write the same columns.

Use a disposable record or dedicated test environment. A negative test can
cause a real mutation precisely when enforcement is broken, so do not run it
against business data without explicit authorization and a safe cleanup plan.
For existing production records, do not rely on an already-denied table-level
operation to prove field-level denial; the test must isolate the field policy.

Expected outcomes:

- restricted field is rejected or ignored according to the documented API
  contract;
- unrestricted fields behave according to the role's table permission;
- direct URL/API use is denied independently of hidden or disabled controls;
- custom FaaS methods enforce the same policy explicitly;
- caches and existing sessions observe revocation within the documented SLA.

## 8. Handoff checklist

- [ ] Complete project access context was confirmed.
- [ ] Official frontend and backend source were inspected.
- [ ] Role/client type, table, fields, and permission rows were resolved by ID.
- [ ] Before-state was captured.
- [ ] API/UI result was compared with PostgreSQL.
- [ ] Any database repair affected exactly one intended row per update.
- [ ] Post-commit state was read in a fresh read-only transaction.
- [ ] Allowed and denied runtime tests were performed safely, or the missing
      test and reason were reported explicitly.
- [ ] Custom APIs/FaaS were audited separately.
- [ ] No credentials or customer-specific IDs were written to the repository.
