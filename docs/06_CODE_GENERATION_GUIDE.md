# 06. Go FaaS Code Generation & `ucode_sdk` Reference

This document serves as the complete technical specification for developers and AI code generators when writing native Go serverless functions (FaaS) using `ucode_sdk` (`github.com/ucode-io/ucode_sdk` v1.0.9).

---

## 🎯 Core Principles

1. **SDK Version Requirement**: Ensure `go.mod` specifies `github.com/ucode-io/ucode_sdk v1.0.9`. If `go.mod` contains older versions (e.g. `v1.0.0`), upgrade via `go get github.com/ucode-io/ucode_sdk@v1.0.9`.
2. **3-Variable Signature Handling**: All `ucode_sdk` calls return `(response, errResp, err)`.
3. **Immediate Error Tracing**: Never ignore `errResp`. Always log `errResp` via zerolog (`req.Logger.Error().Interface("errResp", errResp)`) and return `errResp.Data` to aid debugging.
4. **Structured Request Context**: All functions accept `*models.FunctionRequest` containing `UcodeSdk`, `Logger`, `Data`, `AppId`, `UserId`.
5. **Validation First**: Validate required payload fields before attempting SDK network calls.
6. **Unit Test Coverage**: Every handler MUST have a corresponding table-driven unit test in `*_test.go`.

---

## 🌐 Ingress & Endpoint URL Conventions

1. **Ucode Gateway Invocation**: `https://api.admin.u-code.io/v2/invoke_function/<FUNCTION_SLUG>`
2. **Direct Knative Ingress (Payment Callbacks & Webhooks)**: `https://<FUNCTION_PATH>.knative-fn.u-code.io/`

---

## ⚡ Heavy SQL Pipelines Aggregation Pattern (`ExecAggregation`)

In Ucode, complex SQL queries involving `JOINs`, `GROUP BY`, `HAVING`, date functions (`MIN`, `MAX`), and mathematical aggregations (`SUM`, `AVG`, `COUNT`) are constructed using dynamic **Pipeline Maps**:

```go
pipelineQuery := map[string]any{
    "operation": "SELECT",
    "table":     "products p",
    "columns": []any{
        "p.guid AS product_id",
        "p.name_ru",
        "p.price",
        "COUNT(o.guid) AS total_orders_placed",
        "COALESCE(SUM(o.total_amount), 0) AS gross_revenue",
        "COALESCE(AVG(o.total_amount), 0) AS average_order_value",
        "MIN(o.created_at) AS first_order_date",
        "MAX(o.created_at) AS last_order_date",
    },
    "joins": []any{
        map[string]any{
            "type":  "LEFT JOIN",
            "table": "orders o",
            "on":    "o.product_id = p.guid AND o.deleted_at IS NULL",
        },
    },
    "where":    "p.deleted_at IS NULL AND p.price >= 100.0",
    "group_by": "p.guid, p.name_ru, p.price",
    "having":   "COUNT(o.guid) > 0",
    "order_by": "gross_revenue DESC",
    "page":     1,
    "limit":    20,
}

resp, errResp, err := req.UcodeSdk.Items("products").GetList().Pipelines(pipelineQuery).ExecAggregation()
if err != nil {
    req.Logger.Error().
        Err(err).
        Interface("errResp", errResp).
        Interface("pipeline", pipelineQuery).
        Msg("ExecAggregation pipeline query failed")
    return nil, fmt.Errorf("pipeline execution failed: %w (details: %v)", err, errResp.Data)
}

// Extracted result array: resp.Data.Data.Data
```

---

## 📐 `ucode_sdk` Standard CRUD Cheat Sheet

### 1. `Create` (Insert Record)
```go
resp, errResp, err := req.UcodeSdk.Items("table_slug").Create(payload).Exec()
if err != nil {
    req.Logger.Error().Err(err).Interface("errResp", errResp).Msg("Create failed")
    return nil, fmt.Errorf("failed to create: %w (details: %v)", err, errResp.Data)
}
```

### 2. `GetSingle` (Fetch by GUID)
```go
resp, errResp, err := req.UcodeSdk.Items("table_slug").GetSingle(id).Exec()
if err != nil {
    req.Logger.Error().Err(err).Interface("errResp", errResp).Str("id", id).Msg("GetSingle failed")
    return nil, fmt.Errorf("failed to fetch %s: %w (details: %v)", id, err, errResp.Data)
}
```

### 3. `Update` (Partial Update by GUID)
```go
resp, errResp, err := req.UcodeSdk.Items("table_slug").Update(updatePayload).ExecSingle()
if err != nil {
    req.Logger.Error().Err(err).Interface("errResp", errResp).Str("id", id).Msg("Update failed")
    return nil, fmt.Errorf("failed to update %s: %w (details: %v)", id, err, errResp.Data)
}
```

### 4. `Delete` (Delete Record by GUID)
```go
errResp, err := req.UcodeSdk.Items("table_slug").Delete().Single(id).Exec()
if err != nil {
    req.Logger.Error().Err(err).Interface("errResp", errResp).Str("id", id).Msg("Delete failed")
    return nil, fmt.Errorf("failed to delete %s: %w (details: %v)", id, err, errResp.Data)
}
```
