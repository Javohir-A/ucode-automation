---
name: ucode-faas-generator
description: >-
  Generate, refactor, secure, and test Go serverless functions (FaaS) and CRUD
  operations for Ucode using ucode_sdk with errResp logging. Use for Ucode
  functions, custom endpoints, table CRUD, authentication context, roles,
  permissions, record scope, or authorization testing.
---

# Ucode FaaS Function & Unit Test Generator Skill

This skill allows any AI agent to automatically receive a raw Ucode Go serverless function or specification, structure it according to project best practices, add error handling/logging, and generate comprehensive unit & integration tests.

---

## Mandatory Error Tracing Standard (`errResp`)

In `ucode_sdk`, API calls return 3 values: `resp, errResp, err := req.UcodeSdk.Items("slug").Create(payload).Exec()`.

**Rule**: Always capture `errResp` and log it using structured zerolog logging:
```go
resp, errResp, err := req.UcodeSdk.Items("table_slug").Create(payload).Exec()
if err != nil {
    req.Logger.Error().
        Err(err).
        Interface("errResp", errResp).
        Msg("Operation failed")
    return nil, fmt.Errorf("operation failed: %w (details: %v)", err, errResp.Data)
}
```

---

## Workflow for AI Agent

1. **Analyze Function Purpose**:
   - Identify target tables and fields (`ucodeSdk.Items("table_slug")`).
   - Extract input parameters from `req.Data` or `req.Request.Data`.
   - For roles, permissions, record scope, menus, or custom endpoints, read
     [`../../docs/11_UCODE_PERMISSIONS_AND_RBAC.md`](../../docs/11_UCODE_PERMISSIONS_AND_RBAC.md)
     completely before changing code.

2. **Refactor / Standardize Handler**:
   - Ensure `FunctionRequest` signature (`models.FunctionRequest`) is used.
   - Enforce `errResp` logging with `req.Logger.Error().Interface("errResp", errResp)`.
   - Handle empty inputs and missing data gracefully.
   - Build caller identity only from trusted authenticated context.
   - Authorize every method/action and apply record scope in its query.
   - Deny unknown methods and missing assignments by default.

3. **Generate Unit & Integration Tests**:
   - Create `[function_name]_test.go` adjacent to the function file.
   - Include validation test cases (table-driven testing).

4. **Verify & Execute**:
   - Run `go test -v ./...` on the function package.
