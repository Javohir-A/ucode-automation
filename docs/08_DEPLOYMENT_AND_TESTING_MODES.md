# 08. Deployment Pipeline & FaaS Invocation Specifications

This document details the production API invocation standards for Ucode native serverless functions (`v2/invoke_function/<function-name>`), covering all 5 invocation modes, dedicated Chi Router payment services (`payment-service`), and live production test verification.

---

## 🔗 Dynamic Direct Knative Ingress URL Formula

For any Ucode Knative function with path `<FUNCTION_PATH>` (e.g. `backendchapter-main`, `backendchapter-payment-service`), its direct ingress URL is automatically generated using the following standard pattern:

$$\text{Direct Ingress URL} = \text{https://} \langle \text{FUNCTION\_PATH} \rangle \text{.knative-fn.u-code.io/}$$

---

## 💳 Mode 5: Router-Based Payment Webhook Service (`payment-service`)

Dedicated Chi router payment functions (`backendchapter-payment-service`) handle subpath routing (`/click/prepare`, `/click/complete`, `/payme`, `/health`) via direct HTTP ingress:

### 1. Click Merchant Prepare (`POST /click/prepare`)
```bash
curl -X POST 'https://backendchapter-payment-service.knative-fn.u-code.io/click/prepare' \
  -H 'Content-Type: application/json' \
  --data-raw '{
    "click_trans_id": "112233",
    "merchant_trans_id": "e5898a2a-2c6a-4389-8910-195d51600d3d",
    "amount": 599800.00
  }'
```
**Live Production Response (`STATUS 200 / SUCCESS`)**:
```json
{
  "click_trans_id": "112233",
  "merchant_trans_id": "e5898a2a-2c6a-4389-8910-195d51600d3d",
  "merchant_prepare_id": "e5898a2a-2c6a-4389-8910-195d51600d3d",
  "error": 0,
  "error_note": "Success"
}
```

---

### 2. Click Merchant Complete (`POST /click/complete`)
```bash
curl -X POST 'https://backendchapter-payment-service.knative-fn.u-code.io/click/complete' \
  -H 'Content-Type: application/json' \
  --data-raw '{
    "click_trans_id": "112233",
    "merchant_trans_id": "e5898a2a-2c6a-4389-8910-195d51600d3d",
    "error": 0
  }'
```
**Live Production Response (`STATUS 200 / SUCCESS`)**:
```json
{
  "click_trans_id": "112233",
  "merchant_trans_id": "e5898a2a-2c6a-4389-8910-195d51600d3d",
  "merchant_confirm_id": "e5898a2a-2c6a-4389-8910-195d51600d3d",
  "error": 0,
  "error_note": "Success"
}
```

---

### 3. Service Health Check (`GET /health`)
```bash
curl -X GET 'https://backendchapter-payment-service.knative-fn.u-code.io/health'
```
**Live Production Response (`STATUS 200 / OK`)**:
```json
{
  "service": "payment-service",
  "status": "ok"
}
```

---

## 🛠️ Summary of the 5 FaaS Invocation Modes

| # | Invocation Mode | Target URL / Endpoint | Auth & Headers | Injected Context by Ucode Gateway |
| :--- | :--- | :--- | :--- | :--- |
| **1** | **User Bearer Token (Standard Production)** | `POST https://api.admin.u-code.io/v2/invoke_function/<func-name>` | `Authorization: Bearer <JWT>` | Automatically injects `app_id`, `user_id`, `project_id`, `environment_id` |
| **2** | **API Key Invocation (Server-to-Server)** | `POST https://api.admin.u-code.io/v2/invoke_function/<func-name>` | `Authorization: API-KEY`<br>`x-api-key: <APP_ID>` | Injects `app_id`. *(Must provide `user_id` in body if function requires it)* |
| **3** | **Public Endpoint (`is_public = true`)** | `POST https://api.admin.u-code.io/v2/invoke_function/<func-name>?project-id=<PROJECT_ID>` | `environment-id: <ENV_ID>` *(No Auth Token)* | Requires `"is_public": true` in PostgreSQL `"function"` table |
| **4** | **Local Development Invocation** | `POST http://localhost:8080` | `Content-Type: text/plain` *(No Headers)* | Manually provide `app_id` and `user_id` inside `data` payload |
| **5** | **Direct Knative Ingress (Chi Router Payment Webhooks)** | `POST https://<FUNCTION_PATH>.knative-fn.u-code.io/<subpath>` | `Content-Type: application/json` | Router-based routing (`/click/prepare`, `/click/complete`, `/payme`) for Click & Payme |
