# Ucode Automation Agent Rules

These rules apply to every AI agent working from this repository.

## Mandatory prerequisites

Before reading or changing a Ucode project, the agent must:

1. Make project access intake the first interaction. Obtain the target project
   name, project ID, environment ID, resource ID, API base URL, and a fresh
   project-authorized bearer token from the user. For a copy/migration, obtain
   the equivalent source-project context and a separate source token if needed.
2. Read `docs/01_PROJECT_SETUP.md` and
   `docs/10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md`.
   For authentication, role, permission, menu visibility, access-control, or
   custom-function authorization work, also read
   `docs/11_UCODE_PERMISSIONS_AND_RBAC.md` completely. For explicitly
   authorized direct-database permission verification or repair, also read
   `docs/12_PERMISSION_DATABASE_VERIFICATION.md` completely. For view names,
   localized labels, or view metadata repair, also read
   `docs/13_VIEW_LOCALIZATION.md` completely. For connection-derived table
   filtering or view-independent data APIs, also read
   `docs/14_CONNECTION_SCOPED_TABLE_APIS.md` completely.
3. Create `ucode_repos/` at the repository root and clone or update the
   official Ucode repositories listed in the setup guide.
4. Validate the token with a read-only request before any mutation.
5. Inspect the official frontend request and backend handler/model for the
   operation being performed. Do not invent endpoints or payloads.

Do not inspect or mutate a live project until the complete access context is
available. Database host, port, database name, username, and password are also
required before direct database work, but must not be requested for normal
Admin API automation that does not use the database directly.

## Mutation safety

- Confirm the target project and resource from a read-only response.
- Snapshot the existing object before updating it.
- Preserve IDs, slugs, fields, data, relations, menu placement, and flags that
  are outside the requested change.
- Prefer an in-place update. Never delete and recreate a table to change its
  settings unless the user explicitly approves data and relation loss.
- Do not create, copy, rename, or delete Ucode system tables.
- Verify every mutation with a fresh GET request.
- A UI success notification is not proof of persistence. For direct-database
  permission work, re-read the exact rows in a new read-only transaction and
  compare them with a fresh API response. Stop and report any mismatch.
- Never identify a permission field by display label or row position alone.
  Resolve and mutate by immutable role ID, table slug, field ID, and the
  existing permission-row ID, with an exact affected-row check.
- Never print, save, commit, or place bearer tokens in command history or docs.

## Source priority

Use sources in this order:

1. `ucode_repos/ucode_admin_frontend` for the request made by the current UI.
2. `ucode_repos/ucode_go_admin_api_gateway` for routes, request models, and
   backend behavior.
3. `ucode_repos/ucode_sdk` for FaaS/runtime integration.
4. `ucode_repos/knative-template` for new Knative function scaffolding.

If the repositories and the live platform disagree, stop and report the
version mismatch instead of guessing.

## Permission safety

- Treat frontend routes, hidden menus, disabled buttons, and browser-side
  permission checks as presentation, never as backend authorization.
- Derive caller identity only from authenticated platform context or verified
  token claims. Never trust query/body/object data for caller `user_id`,
  `role_id`, or `client_type_id`.
- Require an explicit operation permission and record-scope decision for every
  custom endpoint or function method. Deny unknown methods and missing
  assignments by default.
- Verify permission changes with direct allowed and denied API tests; a UI
  check alone is insufficient.
