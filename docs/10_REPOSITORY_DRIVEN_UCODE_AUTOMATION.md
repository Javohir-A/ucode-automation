# 10. Repository-Driven Ucode Automation

This is the required operating procedure for an AI agent that creates or
updates Ucode tables, fields, relations, folders, client types, roles, or FaaS
functions.

The central rule is simple: derive the request from the official Ucode source,
authenticate with a fresh user-provided token, preserve the live object, and
verify the result. Do not reverse-engineer a request from memory.

## 1. Required project access intake

The first interaction of every live-project task must collect and confirm the
complete access context. The agent must not inspect or mutate live project data
before this intake is complete.

| Context | Required values |
| --- | --- |
| Target project | Project name, project ID, environment ID, resource ID, resource/service name when known, fresh bearer token, and Admin API base URL |
| Source project for a copy/merge | Source project name, project ID, environment ID, resource ID, resource/service name when known, and a separate token if the target token cannot read the source |
| Direct database access | Host, port, database name, username, password, and SSL requirements—but only when direct database work is explicitly requested and authorized |

Normal metadata automation uses the deployed Ucode Admin API and does not
require database usernames or passwords. Never request unnecessary secrets.

The agent must repeat the target project name and non-secret IDs back to the
user before mutation so the destination is unambiguous. It must never repeat
the bearer token.

## 2. Required source repositories

The agent must create `ucode_repos/` in the root of this documentation
workspace and clone the following repositories:

| Local directory | Clone URL | Used for |
| --- | --- | --- |
| `ucode_admin_frontend` | `https://github.com/Ucode-io/ucode_admin_frontend.git` | Current UI service calls and payload construction |
| `ucode_go_admin_api_gateway` | `https://github.com/Ucode-io/ucode_go_admin_api_gateway.git` | Admin API routes, handlers, request models, and header handling |
| `ucode_sdk` | `https://github.com/Ucode-io/ucode_sdk.git` | Go FaaS integration and data operations |
| `knative-template` | `https://github.com/Ucode-io/knative-template.git` | Official Knative function scaffold |

Run from the `ucode_automation` root:

```bash
mkdir -p ucode_repos
git clone https://github.com/Ucode-io/ucode_admin_frontend.git ucode_repos/ucode_admin_frontend
git clone https://github.com/Ucode-io/ucode_go_admin_api_gateway.git ucode_repos/ucode_go_admin_api_gateway
git clone https://github.com/Ucode-io/ucode_sdk.git ucode_repos/ucode_sdk
git clone https://github.com/Ucode-io/knative-template.git ucode_repos/knative-template
```

If a repository already exists, do not clone over it. Confirm its remote and
update it without discarding local work:

```bash
git -C ucode_repos/<repository> remote -v
git -C ucode_repos/<repository> pull --ff-only
```

These are the canonical repositories required for the automation workflows in
this documentation. A project-specific Knative repository is cloned separately
only when the task includes that function.

## 3. Credential handling and validation

Before calling a live Ucode API, the agent must have all of the following:

- a fresh `Bearer <JWT>` authorization value;
- target project name;
- target Ucode project ID;
- target environment ID;
- target resource ID;
- target resource/service name when known;
- Admin API base URL;
- the equivalent source-project context when copying or comparing projects.

The token is a secret and is runtime-only input. It must never be written to a
Markdown file, source file, script, `.env` file, terminal transcript, log,
commit, or final response. Documentation must use only placeholders such as
`Bearer <JWT_TOKEN>`.

A token can be cryptographically valid but unusable because its server-side
session was revoked. Always validate it with a read-only request against the
exact target project and headers. If validation fails, stop and request a new
token; do not fall back to a token from an earlier task.

## 4. Source-first discovery procedure

For every operation:

1. Search `ucode_admin_frontend` for the UI service method and capture the
   method, URL, query parameters, headers, and complete payload.
2. Search `ucode_go_admin_api_gateway` for the matching route and handler.
   Confirm the request model and the behavior of `project-id`, `project_id`,
   `environment-id`, and `resource-id`.
3. Use `ucode_sdk` only for runtime/FaaS operations; do not substitute an SDK
   data endpoint for an Admin API metadata endpoint.
4. Record only reusable findings in this documentation. Never record live
   secrets or customer identifiers.

Useful searches:

```bash
rg -n "v1/table|v2/fields|client.?type|role|folder|relation" ucode_repos/ucode_admin_frontend
rg -n "UpdateTable|CreateTable|DeleteTable|CreateField|Relation" ucode_repos/ucode_go_admin_api_gateway
rg -n "type UpdateTableRequest|type CreateTableRequest" ucode_repos/ucode_go_admin_api_gateway
```

## 5. Safe live-operation sequence

Every mutation follows this sequence:

1. **Read:** fetch the source object and the current target object.
2. **Compare:** build an explicit source-to-target mapping for IDs and
   relations. Never copy source-project IDs into a target project blindly.
3. **Snapshot:** retain the target response in memory for rollback analysis.
4. **Mutate:** send the smallest official request that performs the requested
   change.
5. **Verify:** GET the object again and check every changed setting.
6. **Report:** state what changed and what was preserved, without exposing the
   token.

For a table update, preserve all unrelated table properties. Do not send a
partial payload until the backend request model and update semantics confirm
that omitted values are safe.

## 6. Login-table example

A normal table becomes an authentication/login table through the official
table update operation; it is not deleted and recreated. The table must already
contain the mapped fields and target-project relations.

The `attributes.auth_info` structure used by the Ucode UI is:

```json
{
  "is_login_table": true,
  "attributes": {
    "auth_info": {
      "client_type_id": "client_type_id",
      "role_id": "role_id",
      "login": "login",
      "password": "password",
      "email": "email",
      "phone": "phone",
      "login_strategy": ["phone", "email", "login"]
    }
  }
}
```

This fragment is explanatory, not a complete update payload. Merge it into the
full payload required by the current `UpdateTableRequest`, preserving the
table's ID, slug, label, menu/folder placement, visibility, cache, sorting,
soft-delete, and other existing flags.

After the update, verify that the official table GET response reports
`is_login_table: true` and returns the exact field mappings and login strategy.

## 7. System-table and deletion rules

- Never create or copy Ucode metadata/system tables.
- Never use deletion as a repair step for a failed update.
- Before an explicitly requested deletion, verify the table ID, project ID,
  environment, resource, relations, and record count with read-only calls.
- A gRPC `no rows in result set` response does not prove that a table was
  deleted. Re-read the table and inspect the gateway handler before taking any
  further action.

## 8. Minimum AI handoff report

The final report must include:

- the object and project that were changed;
- whether it was created or updated in place;
- the settings verified after mutation;
- preserved data, IDs, relations, and menu/folder placement;
- any version mismatch or unresolved API error.

It must not include bearer tokens, passwords, cookies, or session identifiers.
