# ACoop API

Go API starter using Go 1.26.1.

## Run

```powershell
go run ./cmd/api
```

Default database:

```powershell
$env:DATABASE_URL = "postgres://postgres:admin123@localhost:5432/saving_coop?sslmode=disable"
$env:JWT_SECRET = "change-this-secret"
$env:PORT = "8080"
go run ./cmd/api
```

## Login

```powershell
curl -Method POST http://localhost:8080/api/v1/auth/login `
  -ContentType "application/json" `
  -Body '{"email":"noom@gmail.com","password":"<user-login-password>"}'
```

You can also send `username`; the API checks it against `users.username`.

Security behavior:

```text
Password check uses master.users.password_hash with pgcrypto crypt().
Successful login stores only a SHA-256 token hash in auth.user_sessions.
Failed logins are counted in master.users.failed_login_attempts.
After 5 failed passwords for an existing user, the account is locked for 15 minutes.
The API also rate-limits repeated failures per IP + username/email.
Login returns a JWT with `user_id`, `username`, and `role_name` claims.
```

## Users CRUD

Create user:

```powershell
curl -Method POST http://localhost:8080/api/v1/users `
  -Headers @{ Authorization = "Bearer <jwt>" } `
  -ContentType "application/json" `
  -Body '{
    "first_name":"เธงเธฃเธฒเธ เธฃเธ“เน",
    "last_name":"เธเธฑเธเธ—เธฃเนเธ”เธต",
    "username":"waraporn.c",
    "email":"waraporn.c@example.com",
    "phone_number":"087-901-2345",
    "mobile_phone_number":"087-901-2345",
    "role_name":"เน€เธเนเธฒเธซเธเนเธฒเธ—เธตเนเน€เธญเธเธชเธฒเธฃ",
    "position_name":"เน€เธเนเธฒเธซเธเนเธฒเธ—เธตเนเน€เธญเธเธชเธฒเธฃ",
    "profile_image_url":"https://example.com/avatar.png",
    "password":"secret123",
    "status":"active"
  }'
```

Endpoints:

```text
GET    /api/v1/users       requires Authorization: Bearer <jwt>
GET    /api/v1/users/{id}  requires Authorization: Bearer <jwt>
POST   /api/v1/users       requires Authorization: Bearer <jwt>
PUT    /api/v1/users/{id}  requires Authorization: Bearer <jwt>
DELETE /api/v1/users/{id}  requires Authorization: Bearer <jwt>
```

## Roles & Permissions

Tables:

```text
menu             Master menu/permission tree. No CRUD API; add or maintain rows directly in the backend database.
role             Role data shown in the role management screen.
role_menus  Permission mapping between role and menu.
```

Endpoints:

```text
GET    /api/v1/menus       requires Authorization: Bearer <jwt>
GET    /api/v1/roles       requires Authorization: Bearer <jwt>
GET    /api/v1/roles/{id}  requires Authorization: Bearer <jwt>
POST   /api/v1/roles       requires Authorization: Bearer <jwt>
PUT    /api/v1/roles/{id}  requires Authorization: Bearer <jwt>
DELETE /api/v1/roles/{id}  requires Authorization: Bearer <jwt>
```

Create role:

```powershell
curl -Method POST http://localhost:8080/api/v1/roles `
  -Headers @{ Authorization = "Bearer <jwt>" } `
  -ContentType "application/json" `
  -Body '{
    "name":"เน€เธเนเธฒเธซเธเนเธฒเธ—เธตเนเธเธฒเธฃเน€เธเธดเธ",
    "description":"เธเธนเนเธเธเธดเธเธฑเธ•เธดเธเธฒเธเธ”เนเธฒเธเธเธฒเธฃเน€เธเธดเธ เธฃเธฑเธ-เธเนเธฒเธขเน€เธเธดเธ เนเธฅเธฐเธเธฑเธ”เธเธฒเธฃเธเธฑเธเธเธต",
    "color":"#3b82f6",
    "status":"active",
    "permissions":[
      { "menu_id":"1", "can_view":true, "can_create":true, "can_update":true },
      { "menu_id":"2", "can_view":true, "can_export":true }
    ]
  }'
```

For create, update, and delete, the API reads `user_id` from the JWT and stores it in:

```text
created_by
updated_by
deleted_by
```

## Swagger

Open Swagger UI:

```text
http://localhost:8080/swagger
```

OpenAPI spec:

```text
http://localhost:8080/swagger/openapi.yaml
```

## Database

PostgreSQL migrations are in:

```text
db/migrations/000001_create_auth_tables.up.sql
db/migrations/000001_create_auth_tables.down.sql
db/migrations/000002_alter_existing_users_for_postgres_login.up.sql
db/migrations/000002_alter_existing_users_for_postgres_login.down.sql
db/migrations/000003_harden_login_security.up.sql
db/migrations/000003_harden_login_security.down.sql
db/migrations/000004_users_crud_shape.up.sql
db/migrations/000004_users_crud_shape.down.sql
db/migrations/000005_drop_unused_users_columns.up.sql
db/migrations/000005_drop_unused_users_columns.down.sql
db/migrations/000006_users_audit_columns.up.sql
db/migrations/000006_users_audit_columns.down.sql
db/migrations/000007_create_role_permission_tables.up.sql
db/migrations/000007_create_role_permission_tables.down.sql
```

Main login table:

```text
master.users
```

Important fields:

```text
id              BIGINT primary key from existing users table
username        Login username
email           Login email from existing users table
password_hash   Hashed password used by the API
status          active, inactive, locked
last_login_at   Last successful login timestamp
deleted_at      Soft delete marker
created_by      User id from JWT that created the row
updated_by      User id from JWT that last updated the row
deleted_by      User id from JWT that deleted the row
```

Session/token table:

```text
auth.user_sessions
```

Apply with `psql`:

```powershell
createdb saving_coop
psql "postgres://user:password@localhost:5432/saving_coop?sslmode=disable" -f db/migrations/000001_create_auth_tables.up.sql
```

For the existing local database `saving_coop` and existing `users` table:

```powershell
& "C:\Program Files\PostgreSQL\18\bin\psql.exe" "postgres://postgres:admin123@localhost:5432/saving_coop?sslmode=disable" -f db/migrations/000002_alter_existing_users_for_postgres_login.up.sql
```

## Test

```powershell
go test ./...
```
