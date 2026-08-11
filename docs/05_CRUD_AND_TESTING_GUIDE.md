# 05. Go FaaS CRUD & Automated Unit Testing Guide

This guide establishes the coding standards for Go serverless function handlers (`ucode_sdk`) and unit/integration testing patterns in `backendchapter-main`.

---

## 🛑 MANDATORY ERROR TRACING STANDARD (`errResp`)

In `ucode_sdk`, call signatures return 3 values:
```go
resp, errResp, err := req.UcodeSdk.Items("table_slug").Create(payload).Exec()
```

> [!IMPORTANT]
> **Tracing Rule**: When `err != nil`, the middle return value `errResp` contains PostgreSQL error details (`errResp.Data`, `errResp.Description`, `errResp.CustomMessage`).
>
> You MUST **always** log `errResp` using `req.Logger.Error().Err(err).Interface("errResp", errResp)` and include `errResp.Data` in the error response. This allows backend engineers and API clients to immediately trace PostgreSQL & schema errors.

```go
resp, errResp, err := req.UcodeSdk.Items("products").Create(payload).Exec()
if err != nil {
    req.Logger.Error().
        Err(err).
        Interface("errResp", errResp).
        Interface("payload", payload).
        Msg("CreateProduct: UcodeSdk.Create failed")
    return nil, fmt.Errorf("failed to create product: %w (details: %v)", err, errResp.Data)
}
```

---

## 🧪 Testing PostgreSQL Error Responses (`postgres_error_test.go`)

We test PostgreSQL error conditions (e.g. invalid UUIDs, invalid column syntax) to ensure `errResp` is properly captured and formatted:

```go
func TestPostgresError_InvalidUUID(t *testing.T) {
	ucodeSdk, appId := getLiveTestUcodeSdk()

	// Invalid GUID format to trigger PostgreSQL UUID syntax rejection
	invalidID := "not-a-valid-uuid-12345"

	req := &models.FunctionRequest{
		UcodeSdk: ucodeSdk,
		AppId:    appId,
		Data: map[string]any{
			"id": invalidID,
		},
	}

	_, err := GetProductByID(req)
	if err == nil {
		t.Fatal("expected PostgreSQL UUID syntax error from GetProductByID, but got nil error")
	}

	errStr := err.Error()
	if !strings.Contains(errStr, "details:") {
		t.Errorf("expected error message to contain 'details:' section from errResp, got: %s", errStr)
	}
}
```

### Execution Command
```bash
go test -v ./...
```
