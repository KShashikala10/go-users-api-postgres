# Go Users API (PostgreSQL)

## How to Run

1. Install Go & PostgreSQL
2. Create database:
   CREATE DATABASE usersdb;

3. Run migration:
   psql -U postgres -d usersdb -f db/migrations/001_create_users.sql

4. Start server:
   go run cmd/server/main.go

Server runs on http://localhost:3000
