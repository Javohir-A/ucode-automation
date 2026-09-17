# 11. Ucode Permissions and RBAC

This is the project-neutral reference for agents designing, auditing, or
automating permissions in any Ucode project. It covers client types, roles,
table/record/field/action/relation permissions, menu/global permissions,
custom permissions, custom Go functions, record scope, caching, and testing.

Do not treat endpoint names or payloads in this guide as a substitute for the
current official source. Before live access or mutation, follow
[`01_PROJECT_SETUP.md`](./01_PROJECT_SETUP.md) and
[`10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md`](./10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md).

## Contents

1. [Core authorization model](#1-core-authorization-model)
2. [Permission layers](#2-permission-layers)
3. [Table and record permissions](#3-table-and-record-permissions)
4. [Field, action, and relation permissions](#4-field-action-and-relation-permissions)
5. [Menu permissions](#5-menu-permissions)
6. [Global permissions](#6-global-permissions)
7. [Custom permissions](#7-custom-permissions)
8. [Custom functions and APIs](#8-custom-functions-and-apis)
9. [Record scope](#9-record-scope)
10. [Trusted identity](#10-trusted-identity)
11. [Permission caching and invalidation](#11-permission-caching-and-invalidation)
12. [Agent workflow](#12-agent-workflow)
13. [Verification matrix](#13-verification-matrix)
14. [Implementation checklist](#14-implementation-checklist)

## 1. Core authorization model

Ucode permission administration is role-based, but application authorization
usually also needs relationship-based record scope.

```text
Project
└── Client type
    └── Role
        └── Permission category
            ├── Table / record / field / action / relation
            ├── Menu
            ├── Global
            └── Custom permission
```

Use this decision model:

```text
allow = authenticated
        AND operation_allowed(client_type, role, resource, action)
        AND record_in_scope(principal, resource)
```

The first part answers **what may be done**. Record scope answers **to which
rows or resources it may be done**.

Represent the authenticated caller as an immutable principal:

```go
type Principal struct {
    ProjectID    string
    UserID       string
    ClientTypeID string
    RoleID       string
    // Resolve project-specific assignments server-side.
    BranchID     string
    WarehouseIDs []string
}
```

Do not assume role names are globally unique. Use IDs from the target project,
and keep their meaning in versioned configuration rather than duplicated
constants across services.

## 2. Permission layers

| Layer | Purpose | Security boundary? |
| --- | --- | --- |
| Table/record | Allow CRUD operations on a table or its records. | Yes, only where the Ucode data API enforces it. |
| Field | Control field visibility or editing. | Only if API responses and mutations enforce it. |
| Action | Control configured table actions or business operations. | Verify server-side enforcement. |
| Relation | Control linked-record access or relation operations. | Verify server-side enforcement; still apply related-record scope. |
| Menu | Hide or show navigation. | No; presentation only. |
| Global | Grant project/platform-wide capabilities. | Yes if the corresponding Admin API enforces it. |
| Custom | Model application-specific modules and CRUD flags. | Not automatically; the application must consume and enforce it. |
| Frontend route/button | Improve the user experience. | No; browser state can be modified. |
| Custom Go function | Implement application behavior. | Must authenticate and authorize independently. |

For each category, distinguish three questions:

1. Does the admin UI hide or disable something?
2. Does the Ucode API reject a direct request?
3. Does a custom FaaS function using `ucode_sdk` preserve or bypass the
   caller's permission context?

Only direct negative tests establish a security boundary.

## 3. Table and record permissions

Common record operations are:

| Permission | Expected meaning |
| --- | --- |
| `Read` | List or retrieve records. |
| `Write` | Create a record; Ucode may label create as write. |
| `Update` | Modify an existing record. |
| `Delete` | Delete or soft-delete a record. |
| `Public` | Version-dependent; treat as potential unauthenticated exposure until verified. |

Never enable `Public` on business or personal-data tables until its exact
runtime behavior is proven from current source and a live negative test.

When auditing table permission enforcement, test all access paths:

- list and get single;
- aggregation/pipeline;
- create, update, multiple update, delete, and multiple delete;
- export/import;
- relation expansion;
- custom endpoint and FaaS invocation.

A denial on the generated table page does not prove denial through aggregation
or a custom function.

## 4. Field, action, and relation permissions

### Field permissions

Field permissions normally express view and edit access by role. Verify whether
unauthorized fields are removed from API responses and whether unauthorized
fields are rejected or ignored during create/update.

Do not fetch sensitive fields and merely hide them in the frontend. Restrict
the backend projection for values such as passwords, tokens, cost, margin,
salary, balances, credit limits, and internal notes.

### Action permissions

Use action-level permission for business operations more specific than CRUD:

- approve, reject, or moderate;
- post, reverse, or close a transaction;
- export sensitive data;
- assign a user or resource;
- change prices or limits;
- execute a bulk operation.

Verify whether Ucode action permission blocks execution server-side or only
hides the action button. Custom function methods require their own action
policy regardless.

### Relation permissions

Relation permission can control whether a role sees, expands, appends, or
removes links. It does not prove the caller may read every row of the related
table.

```text
relation_access = relation_operation_allowed
                  AND related_table_read_allowed
                  AND related_record_in_scope
```

## 5. Menu permissions

Menu permissions and metadata such as `show_in_menu` control navigation and
discoverability. They must never be treated as API authorization.

```text
Show menu = module_read_allowed AND route_available
Serve API = authenticated AND operation_allowed AND record_in_scope
```

Always test a hidden menu's URL and API directly. The backend must still deny
the operation.

## 6. Global permissions

Global permissions are for capabilities not owned by one ordinary record,
including, depending on the deployed Ucode version:

- managing users, client types, roles, and permission settings;
- changing project or environment settings;
- managing metadata, tables, fields, relations, views, and menus;
- managing functions, hooks, custom endpoints, API keys, and files;
- bulk import/export;
- viewing activity or audit logs.

The exact list and enforcement are version-dependent. Discover them from the
current admin frontend and gateway source before documenting or changing a
project. Keep business administrator roles separate from Ucode platform
administrators.

## 7. Custom permissions

Custom permissions model application modules, optionally in a parent/child
tree. Known deployments expose `read`, `write`, `update`, and `delete`, often
encoded as `"Yes"` and `"No"`. Confirm current models before use.

Begin source discovery with:

```bash
rg -n "custom.?permission|custom-permission|permission/access" \
  ucode_repos/ucode_admin_frontend
rg -n "custom.?permission|CustomPermission|permission/access" \
  ucode_repos/ucode_go_admin_api_gateway
```

Rules for consuming custom permissions:

- derive project, client type, and role from the authenticated session;
- never accept them from URL/query/body as the caller's identity;
- match modules by immutable ID or slug, not mutable display title;
- treat loading, error, missing permission, and `read != Yes` as denied;
- apply create/update/delete independently;
- enforce the same policy in the backend;
- invalidate browser caches on logout, role switch, or permission change.

Do not assume Ucode automatically enforces custom permission data for custom
functions. Prove this behavior or explicitly check it in the application.

## 8. Custom functions and APIs

A single function may dispatch many operations using a body field such as
`method`. Function-level permission cannot safely distinguish a public read
method from a privileged admin method inside the function.

Either split privileged domains into separately permissioned endpoints or add
a deny-by-default policy before dispatch:

```go
type MethodPolicy struct {
    Resource string
    Action   string
}

var methodPolicies = map[string]MethodPolicy{
    "list_orders":   {Resource: "orders", Action: "read"},
    "approve_order": {Resource: "orders", Action: "approve"},
    "delete_order":  {Resource: "orders", Action: "delete"},
}
```

Reject unknown methods and methods without a policy. Do not rely on comments,
handler naming, route hiding, or caller-provided role fields.

For mutations, include the record-scope condition in the update/delete query
and require the expected affected-row count. Avoid an authorized read followed
by an unscoped mutation.

## 9. Record scope

Boolean CRUD is insufficient for most business projects. Define reusable
scopes:

| Scope | Meaning |
| --- | --- |
| `NONE` | No rows. |
| `OWN` | Rows directly owned or assigned to the principal. |
| `OWN_AND_SUBORDINATES` | Own rows plus rows reachable through approved organizational relationships. |
| `ALL` | All rows in the authorized project/resource. |

Translate scope into query predicates:

```text
Client:           WHERE client_id = principal.client_id
Agent:            WHERE agent_id = principal.user_id
Branch employee:  WHERE branch_id = principal.branch_id
Warehouse worker: WHERE warehouse_id IN principal.warehouse_ids
Driver:           WHERE driver_id = principal.user_id
Admin:            no scope predicate only after explicit ALL authorization
```

For generated PostgreSQL table reads, Ucode can derive this predicate from an
authenticated login connection using `record_permission.is_have_condition`
and an `automatic_filter` rule. This avoids duplicating ordinary list APIs in
custom FaaS code. Follow `14_CONNECTION_SCOPED_TABLE_APIS.md`; do not assume
the same runtime behavior for mutations without inspecting and testing the
deployed version.

Resolve assignments from authoritative tables or services. Missing user,
branch, relationship, or warehouse assignment must return no data or `403`,
never all data.

## 10. Trusted identity

Build authorization identity only from platform-injected authenticated context
or cryptographically verified token claims.

Never let caller-controlled query parameters, object data, request body, local
storage, unverified JWT payloads, or client-selected roles replace the
authenticated principal.

Business payloads may name a target user/branch/resource, but authorization
must check that target against the trusted principal's scope. Inspect the
current SDK/template and gateway source to identify which function-envelope
fields are injected and protected; do not infer trust from a field name.

## 11. Permission caching and invalidation

Cache role matrices and resolved assignments, not broad query results or
long-lived final decisions.

```text
perm:v1:{project_id}:{client_type_id}:{role_id}:{permission_version}
scope:v1:{project_id}:{user_id}:{assignment_version}
```

| Cached value | Typical TTL | Invalidate when |
| --- | ---: | --- |
| Role operation matrix | 5–15 minutes | Table/field/action/global/custom permission changes. |
| User scope assignments | 1–5 minutes | Role, branch, warehouse, team, or relationship changes. |
| Final record decision | Avoid or <=30 seconds | Any permission, ownership, relationship, or status change. |

Use cache-aside and exact-key invalidation or version increments. Avoid Redis
`KEYS` scans. A cache outage or lookup error must not become allow. Fall back
to the authoritative source for reads; fail closed for privileged writes when
authorization cannot be established.

Useful invalidation events include permission changes, user-role changes, and
project-specific assignment or relationship changes.

## 12. Agent workflow

For every Ucode permission task:

1. Complete the access intake in `01_PROJECT_SETUP.md` before live access.
2. Read this guide and `10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md`.
3. Update the official source repositories without discarding local changes.
4. Find the UI call in `ucode_admin_frontend`.
5. Find the gateway route, request model, handler, and enforcement.
6. Inspect `ucode_sdk` and the function template for runtime identity context.
7. Read target client types, roles, and permissions with read-only requests.
8. Build an explicit current/desired matrix before mutation.
9. Snapshot every affected object.
10. Send the smallest official mutation and verify with a fresh GET.
11. If direct PostgreSQL verification or repair is explicitly authorized,
    follow `12_PERMISSION_DATABASE_VERIFICATION.md`; do not infer persistence
    from a UI success notification.
12. Test with at least one allowed and one denied user through direct APIs.
13. Report changes, preserved state, and any enforcement uncertainty.

Never write bearer tokens, cookies, passwords, or customer-specific IDs into
this reusable guide.

## 13. Verification matrix

| Case | Expected outcome |
| --- | --- |
| No or invalid token | Authentication denial. |
| Unknown role | `403`. |
| Correct role, wrong client type | `403`. |
| Read allowed; write/update/delete denied | Only read succeeds. |
| Correct operation, out-of-scope row | `403` or non-enumerating `404`. |
| Caller supplies another `user_id` | Ignored as caller identity. |
| Caller supplies admin role/client type | Ignored and denied. |
| Missing assignment | No rows or `403`, never ALL. |
| Hidden menu accessed directly | Backend denies independently. |
| Hidden field requested directly | Field is omitted/denied if it is a security control. |
| Permission service unavailable | Privileged operation does not fail open. |
| Permission changes with warm caches | Revocation occurs within the documented SLA. |
| Multi-method function calls privileged method | Per-method policy denies unauthorized caller. |

Also verify version-specific questions: `Public` behavior; server enforcement
of action/relation/field/menu/custom permissions; exact global capabilities;
permission audit history; and when existing sessions observe changes.

## 14. Implementation checklist

- [ ] Use a trusted immutable principal.
- [ ] Keep client type and role distinct.
- [ ] Maintain one versioned role/client-type registry per project.
- [ ] Declare a policy for every route/function method.
- [ ] Deny unknown methods and missing policies.
- [ ] Enforce scope in list, detail, update, delete, export, and report-token endpoints.
- [ ] Fail closed on missing assignments and authorization errors.
- [ ] Apply field restrictions in backend projections and mutations.
- [ ] Treat menus and frontend controls as presentation only.
- [ ] Enforce custom permissions in custom APIs.
- [ ] Add action permissions beyond CRUD.
- [ ] Cache with versions and targeted invalidation.
- [ ] Log sensitive permission changes and deny decisions.
- [ ] Add direct negative API tests for every role/scope.
- [ ] Re-discover endpoints and payloads from official Ucode source before mutation.
