# ucode-automation

Source-driven documentation and AI operating rules for automating Ucode
projects through the official Ucode Admin API.

## Start here

1. Read [`AGENTS.md`](./AGENTS.md).
2. Follow [`docs/01_PROJECT_SETUP.md`](./docs/01_PROJECT_SETUP.md).
3. Use the complete runbook in
   [`docs/10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md`](./docs/10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md).
4. For roles, permissions, menus, custom permissions, or custom-function
   authorization, read
   [`docs/11_UCODE_PERMISSIONS_AND_RBAC.md`](./docs/11_UCODE_PERMISSIONS_AND_RBAC.md).
5. When a permission task is explicitly authorized for direct PostgreSQL
   verification or repair, follow
   [`docs/12_PERMISSION_DATABASE_VERIFICATION.md`](./docs/12_PERMISSION_DATABASE_VERIFICATION.md).
6. For multilingual view names, follow
   [`docs/13_VIEW_LOCALIZATION.md`](./docs/13_VIEW_LOCALIZATION.md).
7. For view-independent table reads dynamically scoped by authenticated user
   connections, follow
   [`docs/14_CONNECTION_SCOPED_TABLE_APIS.md`](./docs/14_CONNECTION_SCOPED_TABLE_APIS.md).

Before accessing a live project, the operator must provide the project name,
project ID, environment ID, resource ID, Admin API URL, and a fresh
project-authorized bearer token. Source-project access is also required for
copy or migration tasks.

Real credentials must never be committed to this repository.
