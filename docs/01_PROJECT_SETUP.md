# 01. Project & Repository Setup

This document details the setup of the unified project workspace, repository cloning, automated Knative function provisioning via Ucode API, function generation, and local environment integration.

> [!IMPORTANT]
> AI agents must complete the project access intake, official-source bootstrap,
> and credential preflight in
> [10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md](./10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md)
> before accessing a live Ucode project. A fresh bearer token and the exact
> project, environment, and resource IDs must come from the user for each
> automation session.

---

## 🔐 Step 1 — Mandatory Project Access Intake

Project access intake is the first step of every live Ucode task. Before
cloning project-specific code, inspecting live metadata, or making an API call,
the AI must obtain:

### Target project

1. Project name
2. Project ID
3. Environment ID
4. Resource ID for the target database/service
5. Fresh project-authorized `Bearer <JWT_TOKEN>`
6. Admin API base URL, normally `https://api.admin.u-code.io`
7. Database resource/service name when it is known

### Source project, when copying or merging

1. Source project name and project ID
2. Source environment ID
3. Source resource ID
4. Fresh source-project bearer token when the target token cannot read it
5. Source database resource/service name when it is known

### Direct database work only

Database host, port, database name, username, password, and SSL requirements
are required only when the user explicitly requests and authorizes a direct
database audit or operation. They are not required for normal Ucode Admin API
table, field, relation, folder, client-type, or role automation.

If any required value is missing, ambiguous, expired, or belongs to a different
project, the AI must stop before live access and request the correct value.
Credentials are runtime-only secrets and must never be added to this repository.

---

## 🛠️ Automated Knative Function & GitLab Repo Creation API (`v2/function`)

To provision a new native Knative Serverless Function and auto-create its corresponding GitLab repository under Ucode GitLab (`ucode_gitlab`), send a `POST` request to `v2/function`:

```bash
curl --url 'https://api.admin.u-code.io/v2/function?project-id=<PROJECT_ID>' \
  -X 'POST' \
  -H 'Authorization: Bearer <JWT_TOKEN>' \
  -H 'Content-Type: application/json' \
  -H 'environment-id: <ENVIRONMENT_ID>' \
  -H 'resource-id: 78f3641a-76be-456e-8c71-7e33086293f7' \
  --data-raw '{
    "name": "<FUNCTION_SLUG>",
    "description": "",
    "resource_id": "ucode_gitlab",
    "type": "KNATIVE",
    "path": "<FUNCTION_SLUG>",
    "max_scale": 3
  }'
```

### Response Payload (`200 / CREATED`)
```json
{
  "status": "CREATED",
  "description": "The request has been fulfilled and has resulted in one or more new resources being created",
  "data": {
    "id": "1c48c9b9-5ce4-4601-8ad1-80a5d8b30abc",
    "path": "backendchapter-drive-project-copilot",
    "name": "drive-project-copilot",
    "project_id": "25b62bf4-2c3b-4f90-8051-2a4ccecee7b4",
    "environment_id": "6377747b-7eb3-495f-88be-55d6d78dbf05",
    "url": "https://63c1026b-85f7-45ff-95b1-7b9b4720cd03.u-code.io",
    "type": "KNATIVE",
    "branch": "master",
    "repo_id": "6608",
    "max_scale": 3
  },
  "custom_message": ""
}
```

---

## 📁 Workspace Directory Structure

All resources are consolidated inside the main `udevs` workspace:

📍 **Root Folder**: `/Users/udevs/go/src/gitlab.com/udevs/ucode_automation`

```
ucode_automation/
├── AGENTS.md               # Mandatory rules for AI agents
├── ucode_repos/            # Locally cloned official Ucode source repositories
│   ├── ucode_admin_frontend/
│   ├── ucode_go_admin_api_gateway/
│   ├── ucode_sdk/
│   └── knative-template/
├── backendchapter-main/     # Cloned repository & FaaS function source code
│   ├── Makefile
│   ├── .gitlab-ci.yml
│   └── backendchapter-main/ # Go Knative FaaS codebase (handle.go, functions/, models/)
├── docs/                    # Architectural docs, roadmap, & database snapshots
│   ├── ROADMAP.md
│   ├── 01_PROJECT_SETUP.md
│   ├── 02_DATABASE_SCHEMA.md
│   ├── 03_METADATA_BASELINE.md
│   ├── 04_TABLE_PROVISIONING_FLOW.md
│   ├── 05_CRUD_AND_TESTING_GUIDE.md
│   ├── 06_CODE_GENERATION_GUIDE.md
│   ├── 07_ARCHITECTURE_AND_BEST_PRACTICES.md
│   ├── 08_DEPLOYMENT_AND_TESTING_MODES.md
│   ├── 09_UCODE_AUTH_SERVICE_SPEC.md
│   └── 10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md
└── skills/                  # AI Automation Skills
    └── ucode-faas-generator/
        └── SKILL.md
```

## 🔎 Mandatory Official Ucode Source Bootstrap

Before table, field, relation, auth, role, folder, or FaaS automation, create
`ucode_repos/` and clone the canonical repositories:

```bash
mkdir -p ucode_repos
git clone https://github.com/Ucode-io/ucode_admin_frontend.git ucode_repos/ucode_admin_frontend
git clone https://github.com/Ucode-io/ucode_go_admin_api_gateway.git ucode_repos/ucode_go_admin_api_gateway
git clone https://github.com/Ucode-io/ucode_sdk.git ucode_repos/ucode_sdk
git clone https://github.com/Ucode-io/knative-template.git ucode_repos/knative-template
```

The frontend defines what the current UI sends, the gateway defines what the
Admin API accepts and changes, the SDK defines Go runtime integration, and the
template defines the supported function scaffold. See the full mandatory
workflow in [10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md](./10_REPOSITORY_DRIVEN_UCODE_AUTOMATION.md).

## 🔐 Mandatory Credential Preflight

Do not store a real token in this repository. Before live work, the AI must ask
the user for the complete project access context from Step 1, including:

1. `<PROJECT_NAME>` and `<PROJECT_ID>`
2. `<ENVIRONMENT_ID>`
3. `<RESOURCE_ID>` and the resource/service name when known
4. `Bearer <JWT_TOKEN>` authorized for that project
5. Source-project equivalents when cloning, comparing, or merging
6. The Admin API base URL

The AI must first make a read-only request with those exact values. A failed or
revoked token must be replaced by the user; it must never be taken from old
documentation, chat history, source files, or another project.

---

## 🔄 Repository Cloning & Function Scaffold Generation

1. **Git Remote**: `git@gitlab.udevs.io:ucode/knative/backendchapter-main.git`
2. **Knative Function Command**:
   ```bash
   make gen-function
   ```
   *Which executes*:
   ```bash
   func create backendchapter-main -l go -t function --repository https://github.com/Ucode-io/knative-template
   ```
3. **Pipeline Alignment**:
   Ucode's `.gitlab/ci/deploy.gitlab-ci.yml` expects `cd $CI_PROJECT_NAME` before calling `func deploy`. Generating inside `backendchapter-main/backendchapter-main` perfectly aligns with CI/CD deployment.
