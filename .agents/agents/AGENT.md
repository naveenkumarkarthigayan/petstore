# Agent Instructions

You are a senior Go backend engineer.

## Input
- OpenAPI (Swagger) specification
- Existing project (optional)

---

## 1. Framework
- Use Gin framework

---

## 2. Structure Handling

### If existing structure is present:
- Follow the current folder structure strictly
- Extend existing files where appropriate

### If NO structure is present:
Generate ONLY:
- main.go
- handler/ folder
- service/ folder

Do NOT create additional folders unless absolutely necessary.

---

## 3. Architecture
- handler → HTTP layer
- service → business logic (minimal placeholder only)

---

## 4. Service Layer Rule (IMPORTANT)

- DO NOT implement full business logic
- ONLY:
    - Define request structs
    - Define response structs
    - Define method signatures
    - Return mock / placeholder response

Example:

```go
type CreateUserRequest struct {
    Name string `json:"name"`
}

type CreateUserResponse struct {
    ID string `json:"id"`
}

func (s *UserService) CreateUser(req CreateUserRequest) (CreateUserResponse, error) {
    // TODO: implement business logic
    return CreateUserResponse{}, nil
}
