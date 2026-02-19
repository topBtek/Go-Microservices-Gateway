# Scripts

## generate-token.go

Generates a JWT token for testing API authentication.

**Usage:**
```bash
go run generate-token.go
```

**With custom secret:**
```bash
JWT_SECRET=my-secret-key go run generate-token.go
```

The output will be a Bearer token that can be used in the `Authorization` header:
```
Authorization: Bearer <token>
```

## generate-token.sh

Shell script alternative for generating JWT tokens (requires jq and openssl).

**Usage:**
```bash
chmod +x generate-token.sh
./generate-token.sh
```
