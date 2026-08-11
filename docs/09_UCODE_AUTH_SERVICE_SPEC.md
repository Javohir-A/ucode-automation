# 09. Ucode Auth Service & Security Specifications (`auth_service`)

This document provides a comprehensive guide to Ucode Platform's core authentication engine, database architecture (`auth_service`), login strategies, session & token management, SMS OTP passcodes, and Go FaaS authorization patterns.

---

## 🗄️ 1. `auth_service` PostgreSQL Database Architecture

The Ucode core authentication engine is backed by the `auth_service` database on `postgresql01.u-code.io:30032`.

### Core Tables in `auth_service`:

| Table Name | Primary Keys & Foreign Keys | Description & Fields |
| :--- | :--- | :--- |
| `api_keys` | `id` (PK), `app_id` (UNIQUE), `client_platform_id` (FK) | Stores application API keys for Mode 2 authentication (`Authorization: API-KEY`, `x-api-key: <app_id>`). Contains `app_secret`, `role_id`, `environment_id`, `project_id`, `client_type_id`, `rps_limit` (default 10), `monthly_request_limit` (default 2M). |
| `session` | `id` (PK), `user_id` (Index), `integration_id` | Tracks active JWT sessions. Contains `user_id`, `user_id_auth`, `role_id`, `client_type_id`, `project_id`, `env_id`, `client_id`, `ip`, `data` (User-Agent), `expires_at`, `last_activity_at`. |
| `passcode` | `id` (PK) | Stores temporary hashed OTP passcodes. Fields: `hashed_code`, `state`, `type` (`SMS`, `EMAIL`), `item` (phone/email), `created_at`, `expires_at`. |
| `sms_otp_settings` | `id` (PK), `(project_id, environment_id)` (UNIQUE) | Configures SMS gateway credentials per project. Fields: `login`, `password`, `originator` (e.g. `3700`), `number_of_otp` (e.g. 4), `default_otp`. |
| `login_strategy` | `id` (PK) | Configures enabled login strategies per project (`PHONE_PWD`, `EMAIL_PWD`, `SMS_OTP`, `EMAIL_OTP`, `APPLE`, `GOOGLE`). |
| `login_platform_setting` | `id` (PK) | Platform-specific login rules and client configurations. |
| `user` & `user_info` | `id` (PK) | Primary user identity records across projects. |

---

## 🔑 2. Ucode Auth API Endpoints (`https://api.auth.u-code.io`)

### A. Login with Strategy (`POST /v2/login/with-option?project-id=<PROJECT_ID>`)

* **Endpoint**: `POST https://api.auth.u-code.io/v2/login/with-option?project-id=<PROJECT_ID>`
* **Headers**:
  ```http
  Content-Type: application/json
  Environment-Id: <ENVIRONMENT_ID>
  Resource-Id: <RESOURCE_ID>
  ```
* **Payload (`PHONE_PWD`)**:
  ```json
  {
    "login_strategy": "PHONE_PWD",
    "data": {
      "phone": "+998900139915",
      "password": "<USER_PASSWORD>",
      "role_id": "<ROLE_ID>",
      "client_type_id": "<CLIENT_TYPE_ID>"
    }
  }
  ```
* **Success Response (`STATUS 200 / CREATED`)**:
  ```json
  {
    "status": "CREATED",
    "data": {
      "token": "<JWT_TOKEN>",
      "user_id": "<USER_ID>",
      "user_id_auth": "<AUTH_USER_ID>",
      "role_id": "<ROLE_ID>",
      "client_type_id": "<CLIENT_TYPE_ID>"
    }
  }
  ```

---

### B. SMS / Email Passcode Generation (`POST /v2/passcode/send?project-id=<PROJECT_ID>`)

* **Endpoint**: `POST https://api.auth.u-code.io/v2/passcode/send?project-id=<PROJECT_ID>`
* **Headers**: `Environment-Id: <ENVIRONMENT_ID>`
* **Payload**:
  ```json
  {
    "phone": "+998900139915",
    "type": "SMS"
  }
  ```

---

### C. Passcode Verification (`POST /v2/passcode/verify?project-id=<PROJECT_ID>`)

* **Endpoint**: `POST https://api.auth.u-code.io/v2/passcode/verify?project-id=<PROJECT_ID>`
* **Payload**:
  ```json
  {
    "phone": "+998900139915",
    "code": "1234",
    "type": "SMS"
  }
  ```

---

## 🔒 3. Password Hashing in Go FaaS (`bcrypt`)

When storing or verifying passwords in custom database tables (`person`, `employee`, `user`):

```go
package helper

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword generates a bcrypt hash of the plain text password.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// ComparePassword compares a bcrypt hashed password with a plain text password.
func ComparePassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
```

---

## ⚡ 4. Custom Auth Handler Pattern in Go FaaS

Custom authorization functions (e.g. `my-fidani-authorization`) combine `ucode_sdk` database lookups with `api.auth.u-code.io` token generation:

```go
package helper

import (
	"encoding/json"
	"fmt"
	"net/http"

	"function/models"
	"github.com/spf13/cast"
	"golang.org/x/crypto/bcrypt"
)

const AuthBaseUrl = "https://api.auth.u-code.io"

func LoginUserHandler(req *models.FunctionRequest) (map[string]any, error) {
	phone := cast.ToString(req.Data["phone"])
	password := cast.ToString(req.Data["password"])

	if phone == "" || password == "" {
		return nil, fmt.Errorf("phone and password are required")
	}

	// 1. Fetch user from table using ucode_sdk
	resp, _, err := req.UcodeSdk.Items("person").
		GetList().
		Filter(map[string]any{"phone_number": phone}).
		Exec()

	if err != nil || len(resp.Data.Data.Response) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	person := resp.Data.Data.Response[0]
	hashedPassword := cast.ToString(person["password"])
	roleId := cast.ToString(person["role_id"])
	clientTypeId := cast.ToString(person["client_type_id"])

	// 2. Verify password via bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return nil, fmt.Errorf("incorrect password")
	}

	// 3. Delegate to api.auth.u-code.io for JWT session token generation
	authBody := map[string]any{
		"login_strategy": "PHONE_PWD",
		"data": map[string]any{
			"phone":          phone,
			"password":       password,
			"role_id":        roleId,
			"client_type_id": clientTypeId,
		},
	}

	authUrl := fmt.Sprintf("%s/v2/login/with-option?project-id=%s", AuthBaseUrl, req.ProjectId)
	headers := map[string]string{
		"Content-Type":   "application/json",
		"Environment-Id": req.EnvironmentId,
	}

	authResp, err := req.UcodeSdk.DoRequest(authUrl, http.MethodPost, authBody, headers)
	if err != nil {
		return nil, fmt.Errorf("auth service request failed: %w", err)
	}

	var authResult map[string]any
	json.Unmarshal(authResp, &authResult)

	return authResult, nil
}
```
