
# 🚀 Go Users API (GoFiber + PostgreSQL)
![Go](https://img.shields.io/badge/Go-1.20+-00ADD8?logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-Web%20Framework-orange?logo=fiber&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14+-blue?logo=postgresql&logoColor=white)
![REST API](https://img.shields.io/badge/API-REST%20API-green)
![Status](https://img.shields.io/badge/Status-Active-brightgreen)
![License](https://img.shields.io/badge/License-Open--Source-lightgrey)
![Contributions](https://img.shields.io/badge/Contributions-Welcome-purple)

A simple and clean **REST API** built using **Golang**, **Fiber**, and **PostgreSQL**.  
This project stores a user's **name** and **date of birth**, and dynamically calculates age when fetching user details.

---

## 📌 Features
- ➕ Create a new user  
- 📥 Fetch all users  
- 🔍 Get user by ID  
- ✏ Update user  
- ❌ Delete user  
- 🧠 Dynamic age calculation  
- 🗄️ PostgreSQL database  
- ⚡ Fast Fiber framework  
- 🧹 Clean project architecture  

---

## 📁 Project Structure
```

go-users-api-postgres/
│── cmd/
│   └── server/
│       └── main.go
│
│── db/
│   └── migrations/
│       └── 001_create_users.sql
│
│── internal/
│   ├── models/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── routes/
│
│── go.mod
│── go.sum
│── README.md

````

---

## 🗄️ Database

### **Table: users**
| Field | Type   | Description     |
|-------|--------|-----------------|
| id    | SERIAL | Primary Key     |
| name  | TEXT   | User name       |
| dob   | DATE   | Date of Birth   |

### SQL Migration:
```sql
CREATE TABLE IF NOT EXISTS users (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  dob DATE NOT NULL
);
````

---

## 🚀 Running the Project

### 1️⃣ Install Requirements

* Go **1.20+**
* PostgreSQL **14+**
* VS Code (optional)

---

### 2️⃣ Create the Database

PowerShell:

```bash
psql -U postgres
```

Inside `psql`:

```sql
CREATE DATABASE usersdb;
```

Exit:

```
\q
```

---

### 3️⃣ Run the Migration

```bash
psql -U postgres -d usersdb -f db/migrations/001_create_users.sql
```

Expected:

```
CREATE TABLE
```

---

### 4️⃣ Run the Server

```bash
go run cmd/server/main.go
```

If successful:

```
Server running on :3000
```

---

## 🛠 API Endpoints

### ➕ Create User

**POST** `/users`

Body:

```json
{
  "name": "Alice",
  "dob": "1990-05-10T00:00:00Z"
}
```

PowerShell:

```powershell
Invoke-RestMethod -Uri "http://localhost:3000/users" `
-Method POST `
-Headers @{"Content-Type"="application/json"} `
-Body '{"name":"Alice","dob":"1990-05-10T00:00:00Z"}'
```

---

### 📥 Get All Users

**GET** `/users`

```powershell
Invoke-RestMethod -Uri "http://localhost:3000/users"
```

---

### 🔍 Get User by ID

**GET** `/users/:id`

---

### ✏ Update User

**PUT** `/users/:id`

---

### ❌ Delete User

**DELETE** `/users/:id`

---

## 🧠 Age Calculation Logic

Age is **not** stored in the database.
It is calculated dynamically:

```go
age := today.Year() - dob.Year()
```

---

## 📦 Tech Stack

* Golang
* Fiber Web Framework
* PostgreSQL
* Go Modules
* psql CLI

---

## 🤝 Contributing

Pull requests are welcome!
Feel free to report issues or suggest new improvements.

---

## 📝 License

This project is open-source and free to use.




