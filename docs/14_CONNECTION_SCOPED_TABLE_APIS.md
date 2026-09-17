# 14. Connection-Scoped Table APIs

Ucode can apply role-specific row filtering to its existing generated table
read APIs. A microfrontend can call a generic table endpoint without sending a
branch, organization, client, warehouse, or other scope identifier. The
gateway derives identity and connections from the authenticated token, and the
object-builder adds the configured predicate server-side.

This is a reusable platform feature. The `warehouse`/`branches` case below is
an example, not a hard-coded special case.

## 1. Request flow

```text
authenticated request
  -> gateway verifies token
  -> gateway injects user_id, role_id, client_type_id, and tables connections
  -> object-builder loads record_permission for role + target table
  -> when is_have_condition=true, it loads the active read automatic_filter
  -> connection object_id becomes a mandatory table-field filter
  -> filtered rows are returned
```

The client must not submit its own identity or authorization scope. In the
inspected gateway, values such as `tables`, `user_id_from_token`,
`role_id_from_token`, and `client_type_id_from_token` are populated from the
verified authentication context after request parsing.

## 2. View-independent read API

Use the generic table list route when the consumer does not need a particular
view's columns or layout:

```http
POST /v2/object/get-list/{table_slug}
Authorization: Bearer <project-authorized-token>
Content-Type: application/json

{
  "data": {
    "limit": 20,
    "offset": 0
  }
}
```

Include the current project/environment/resource context required by the
deployed gateway. Never commit a real token or copy it into documentation.

The response shape observed for PostgreSQL projects is:

```text
data.data.response = rows
data.data.count    = total matching rows
```

The view-aware v3 route can return the same table data while carrying menu and
view path segments. Do not use fake menu/view IDs merely because one deployed
handler currently ignores them; that is an implementation detail and can
change. Prefer the v2 table route for a genuinely view-independent consumer.

## 3. Configuration model

Two pieces work together for the target role and table:

1. The active `record_permission` row allows read and has
   `is_have_condition = true`.
2. An active `automatic_filter` read rule maps a target table field to a login
   connection table.

Conceptual rule:

```text
role:         warehouse worker
table_slug:   warehouse
method:       read
custom_field: branches_id
object_field: branches
```

At runtime this becomes:

```text
warehouse.branches_id = authenticated_tables["branches"].object_id
```

For a relation-aware rule, deployed metadata can encode the connection table
and relation ID together in `object_field`, for example
`branches#<relation-id>`. The object-builder resolves the relation's
`field_from` rather than trusting a display label. Always build or update the
rule through the current official permission API discovered from source. If
explicitly authorized to inspect PostgreSQL, verify the resolved relation and
exact rows using `12_PERMISSION_DATABASE_VERIFICATION.md`.

## 4. Dynamic behavior across roles

The endpoint is generic, but authorization remains role-specific:

| Role state | Expected result |
| --- | --- |
| Read allowed + valid connection filter | Only rows matching the token connection. |
| Read allowed + explicit unrestricted policy | All rows allowed by that role. |
| Read denied | Request denied. |
| Condition enabled + missing/stale connection | No matching rows or denial; never silently broaden to all rows. |
| Different connection object | Rows for that authenticated connection. |

Configuring one role does not automatically configure every role. Reuse the
same pattern for each role that requires connection scope, and deliberately
leave privileged roles unrestricted only when the policy says `ALL`.

## 5. Frontend integration pattern

Keep authorization decisions out of the microfrontend:

```js
const response = await api.post("/object/get-list/warehouse", {
  data: { limit: 20, offset: 0 },
});

const rows = response.data?.data?.data?.response ?? [];
const options = rows.map((row) => ({
  ...row,
  label: row.name,
  value: row.guid,
}));
```

Do not add `branches_id` from local storage, URL parameters, form state, or a
decoded-but-unverified token. The gateway supplies the verified connection.
Frontend filters may narrow the authorized result further, but they must never
define or broaden security scope.

When replacing an existing custom endpoint, scope the integration narrowly.
Preserve special business flows that intentionally use a different policy,
such as a receiving workflow fixed to a designated branch, until their rules
are explicitly migrated and tested.

## 6. Security and version boundaries

The inspected runtime helper selects active automatic filters with
`method = 'read'`. Although the permission model can store rules for write,
update, and delete, do not infer that the deployed mutation paths enforce them
identically. Inspect each handler and run direct negative tests before treating
mutation filters as a security boundary.

Also test list variants independently:

- generic list;
- view-aware list;
- aggregation and reports;
- get-single by ID;
- export/import;
- relation expansion;
- custom functions using an API key.

A correctly filtered list does not prove an out-of-scope record cannot be read
by ID or through another endpoint.

## 7. Verification checklist

- [ ] Target role, table, relation, field, and connection table were resolved by immutable identifiers.
- [ ] Read permission is allowed and `is_have_condition` is enabled.
- [ ] Exactly one intended active read automatic-filter rule is present.
- [ ] A token with connection A returns only A rows.
- [ ] A token with connection B returns only B rows.
- [ ] Missing or invalid connection fails closed.
- [ ] A caller-supplied scope cannot broaden the result.
- [ ] A denied role cannot read the table.
- [ ] Privileged roles return broader data only by explicit policy.
- [ ] Get-single, aggregation, exports, relations, and mutations were tested separately.
- [ ] No bearer token, API key, password, or customer-specific identifier was committed.
