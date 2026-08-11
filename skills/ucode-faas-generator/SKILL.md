---
name: ucode-faas-generator
description: >-
  Skill for rapidly generating, refactoring, and testing Go serverless functions (FaaS)
  and CRUD operations for Ucode platform using ucode_sdk with errResp logging.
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

2. **Refactor / Standardize Handler**:
   - Ensure `FunctionRequest` signature (`models.FunctionRequest`) is used.
   - Enforce `errResp` logging with `req.Logger.Error().Interface("errResp", errResp)`.
   - Handle empty inputs and missing data gracefully.

3. **Generate Unit & Integration Tests**:
   - Create `[function_name]_test.go` adjacent to the function file.
   - Include validation test cases (table-driven testing).

4. **Verify & Execute**:
   - Run `go test -v ./...` on the function package.
