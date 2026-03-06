# 📚 Bookstore API — Golang + Gin + GORM + JWT

Backend REST API untuk aplikasi ecommerce toko buku.
Dibangun dengan **Go**, **Gin Framework**, **MySQL**, **GORM**, dan **JWT Authentication**.

---

## 🗂️ Struktur Project

```
bookstore-api/
├── cmd/
│   └── main.go                  ← Entry point aplikasi, dependency injection
│
├── config/
│   ├── config.go                ← Load konfigurasi dari .env
│   └── database.go              ← Koneksi MySQL + GORM auto-migrate
│
├── models/
│   ├── user.go                  ← Model User (users table)
│   ├── category.go              ← Model Category (categories table)
│   ├── book.go                  ← Model Book (books table)
│   ├── cart.go                  ← Model Cart + CartItem
│   └── order.go                 ← Model Order + OrderItem
│
├── repositories/
│   ├── user_repository.go       ← Interface + implementasi query User
│   ├── category_repository.go   ← Interface + implementasi query Category
│   ├── book_repository.go       ← Interface + implementasi query Book
│   ├── cart_repository.go       ← Interface + implementasi query Cart
│   └── order_repository.go      ← Interface + implementasi query Order
│
├── services/
│   ├── auth_service.go          ← Logika bisnis: register, login
│   ├── category_service.go      ← Logika bisnis: CRUD kategori
│   ├── book_service.go          ← Logika bisnis: CRUD buku, search
│   ├── cart_service.go          ← Logika bisnis: add/update/remove cart
│   └── order_service.go         ← Logika bisnis: checkout, order history
│
├── controllers/
│   ├── auth_controller.go       ← Handler HTTP: register, login, me
│   ├── category_controller.go   ← Handler HTTP: CRUD kategori
│   ├── book_controller.go       ← Handler HTTP: CRUD buku
│   ├── cart_controller.go       ← Handler HTTP: cart operations
│   ├── order_controller.go      ← Handler HTTP: checkout, orders
│   └── helpers.go               ← Fungsi helper shared di controller
│
├── middleware/
│   ├── auth_middleware.go       ← JWT validation middleware
│   └── admin_middleware.go      ← Role-based access control middleware
│
├── routes/
│   └── routes.go                ← Setup semua route Gin
│
├── utils/
│   ├── response.go              ← Standard API response helpers
│   ├── jwt.go                   ← JWT generate dan validate
│   ├── slug.go                  ← Slug + order number generator
│   └── pagination.go            ← Pagination parameter parser
│
├── go.mod
├── .env.example
├── Makefile
└── README.md
```

---

## 🗄️ Database Schema

### Tabel: `users`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| name | VARCHAR(255) | Nama lengkap |
| email | VARCHAR(255) UNIQUE | Email login |
| password | VARCHAR(255) | Bcrypt hash |
| role | ENUM('admin','user') | Default: 'user' |
| phone | VARCHAR(20) NULL | Nomor telepon |
| address | TEXT NULL | Alamat lengkap |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |

### Tabel: `categories`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| name | VARCHAR(255) UNIQUE | Nama kategori |
| slug | VARCHAR(255) UNIQUE | URL-friendly |
| description | TEXT NULL | Deskripsi |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |

### Tabel: `books`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| category_id | BIGINT UNSIGNED FK | → categories.id |
| title | VARCHAR(255) | Judul buku |
| slug | VARCHAR(255) UNIQUE | URL-friendly |
| author | VARCHAR(255) | Penulis |
| publisher | VARCHAR(255) | Penerbit |
| isbn | VARCHAR(20) UNIQUE NULL | ISBN |
| description | TEXT NULL | Sinopsis |
| price | DECIMAL(12,2) | Harga |
| stock | INT UNSIGNED | Stok, default 0 |
| cover_image | VARCHAR(255) NULL | URL/path cover |
| published_at | DATE NULL | Tanggal terbit |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |

### Tabel: `carts`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| user_id | BIGINT UNSIGNED UNIQUE FK | → users.id (1 cart/user) |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |

### Tabel: `cart_items`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| cart_id | BIGINT UNSIGNED FK | → carts.id |
| book_id | BIGINT UNSIGNED FK | → books.id |
| quantity | INT UNSIGNED | Default 1 |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |
| UNIQUE | (cart_id, book_id) | Satu buku 1x per cart |

### Tabel: `orders`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| user_id | BIGINT UNSIGNED FK | → users.id |
| order_number | VARCHAR(50) UNIQUE | ORD-YYYYMMDD-XXXXXX |
| status | ENUM | pending/processing/shipped/delivered/cancelled |
| total_price | DECIMAL(12,2) | Total harga |
| shipping_name | VARCHAR(255) | Nama penerima |
| shipping_phone | VARCHAR(20) | Telepon penerima |
| shipping_address | TEXT | Alamat pengiriman |
| notes | TEXT NULL | Catatan |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |

### Tabel: `order_items`
| Field | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED PK | Auto increment |
| order_id | BIGINT UNSIGNED FK | → orders.id |
| book_id | BIGINT UNSIGNED FK | → books.id |
| title | VARCHAR(255) | **Snapshot** judul saat checkout |
| author | VARCHAR(255) | **Snapshot** penulis saat checkout |
| price | DECIMAL(12,2) | **Snapshot** harga saat checkout |
| quantity | INT UNSIGNED | Jumlah dibeli |
| subtotal | DECIMAL(12,2) | price × quantity |
| created_at | TIMESTAMP | - |
| updated_at | TIMESTAMP | - |

### Entity Relationship Diagram

```
users (1) ──── (1) carts (1) ──── (N) cart_items (N) ──── (1) books
  │                                                               │
  └── (1) ──── (N) orders (1) ──── (N) order_items (N) ─────────┘
                                                      categories (1) ──── (N) books
```

---

## ⚙️ Instalasi & Setup

### Prerequisites
- Go 1.21+
- MySQL 8.0+

### 1. Clone / Buat Direktori Project
```bash
mkdir bookstore-api && cd bookstore-api
```

### 2. Inisialisasi Go Module
```bash
go mod init bookstore-api
```

### 3. Salin Semua File dari Project Ini
Salin semua file sesuai struktur direktori di atas.

### 4. Download Dependencies
```bash
go mod tidy
# atau
make tidy
```

### 5. Setup Environment Variables
```bash
cp .env.example .env
# Edit .env sesuai konfigurasi database Anda
```

Isi file `.env`:
```env
APP_ENV=development
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=bookstore_db

JWT_SECRET=your_very_secret_and_long_random_key_here
JWT_EXPIRED_HOURS=72
```

### 6. Buat Database MySQL
```sql
CREATE DATABASE bookstore_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 7. Jalankan Aplikasi
```bash
# Development
go run ./cmd/main.go
# atau
make run

# Build binary
make build
./bin/bookstore-api
```

Saat pertama kali dijalankan, GORM akan otomatis membuat semua tabel (auto-migrate):
1. `users`
2. `categories`
3. `books`
4. `carts`
5. `cart_items`
6. `orders`
7. `order_items`

### 8. (Opsional) Hot Reload dengan Air
```bash
go install github.com/air-verse/air@latest
air
```

---

## 🏗️ Arsitektur

```
HTTP Request
     │
     ▼
  Router (routes/routes.go)
     │
     ▼
  Middleware (JWT Auth, Admin Role Check)
     │
     ▼
  Controller (controllers/)      ← Terima request, parse input, kirim response
     │
     ▼
  Service (services/)            ← Business logic, validasi, orkestrasi
     │
     ▼
  Repository (repositories/)     ← Query database via GORM
     │
     ▼
  Database (MySQL)
```

**Prinsip Dependency Injection:**
```
main.go
  ├── New Repository (terima *gorm.DB)
  ├── New Service (terima Repository interface)
  ├── New Controller (terima Service interface)
  └── Setup Router (terima Controller)
```

---

## 🛣️ Daftar API Endpoints

### Base URL: `http://localhost:8080/api/v1`

### 🔓 Public Endpoints

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| POST | `/auth/register` | Daftar akun baru |
| POST | `/auth/login` | Login |
| GET | `/categories` | Daftar semua kategori |
| GET | `/categories/:id` | Detail kategori |
| GET | `/books` | Daftar buku (search & filter) |
| GET | `/books/:id` | Detail buku |
| GET | `/health` | Health check |

### 🔐 User Endpoints (Perlu Token)

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/auth/me` | Profil user saat ini |
| GET | `/cart` | Lihat isi cart |
| POST | `/cart/items` | Tambah buku ke cart |
| PUT | `/cart/items/:id` | Update quantity |
| DELETE | `/cart/items/:id` | Hapus item dari cart |
| DELETE | `/cart` | Kosongkan cart |
| GET | `/orders` | Daftar order saya |
| GET | `/orders/:id` | Detail order |
| POST | `/orders/checkout` | Checkout |

### 👑 Admin Endpoints (Perlu Token + Role Admin)

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| POST | `/admin/categories` | Buat kategori |
| PUT | `/admin/categories/:id` | Update kategori |
| DELETE | `/admin/categories/:id` | Hapus kategori |
| POST | `/admin/books` | Tambah buku |
| PUT | `/admin/books/:id` | Update buku |
| DELETE | `/admin/books/:id` | Hapus buku |

---

## 📡 Contoh Request & Response

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Budi Santoso",
    "email": "budi@example.com",
    "password": "rahasia123",
    "phone": "081234567890",
    "address": "Jl. Merdeka No. 1, Jakarta"
  }'
```

**Response (201):**
```json
{
  "success": true,
  "message": "Registration successful",
  "data": {
    "user": {
      "id": 1,
      "name": "Budi Santoso",
      "email": "budi@example.com",
      "role": "user",
      "phone": "081234567890",
      "address": "Jl. Merdeka No. 1, Jakarta",
      "created_at": "2025-01-01T10:00:00Z",
      "updated_at": "2025-01-01T10:00:00Z"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer"
  }
}
```

---

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "budi@example.com",
    "password": "rahasia123"
  }'
```

**Response (200):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { "id": 1, "name": "Budi Santoso", "email": "budi@example.com", "role": "user" },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer"
  }
}
```

---

### Daftar Buku (dengan Search & Filter)
```bash
curl "http://localhost:8080/api/v1/books?search=laskar&category_id=1&in_stock=true&sort_by=price&sort_order=asc&page=1&per_page=10"
```

**Response (200):**
```json
{
  "success": true,
  "message": "Books retrieved successfully",
  "data": [
    {
      "id": 1,
      "category_id": 1,
      "category": { "id": 1, "name": "Novel", "slug": "novel" },
      "title": "Laskar Pelangi",
      "slug": "laskar-pelangi-a1b2c3",
      "author": "Andrea Hirata",
      "publisher": "Bentang Pustaka",
      "isbn": "978-979-1227-46-4",
      "price": 79000,
      "stock": 150,
      "published_at": "2005-01-01T00:00:00Z",
      "created_at": "2025-01-01T08:00:00Z",
      "updated_at": "2025-01-01T08:00:00Z"
    }
  ],
  "meta": {
    "current_page": 1,
    "per_page": 10,
    "total": 60,
    "last_page": 6,
    "from": 1,
    "to": 10
  }
}
```

---

### Tambah Buku (Admin)
```bash
curl -X POST http://localhost:8080/api/v1/admin/books \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin_token>" \
  -d '{
    "category_id": 1,
    "title": "Laskar Pelangi",
    "author": "Andrea Hirata",
    "publisher": "Bentang Pustaka",
    "isbn": "978-979-1227-46-4",
    "description": "Novel fenomenal karya Andrea Hirata",
    "price": 79000,
    "stock": 150,
    "published_at": "2005-01-01"
  }'
```

---

### Tambah ke Cart
```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <user_token>" \
  -d '{ "book_id": 1, "quantity": 2 }'
```

**Response (200):**
```json
{
  "success": true,
  "message": "Item added to cart successfully",
  "data": {
    "id": 1,
    "user_id": 2,
    "items": [
      {
        "id": 1,
        "cart_id": 1,
        "book_id": 1,
        "quantity": 2,
        "book": {
          "id": 1,
          "title": "Laskar Pelangi",
          "price": 79000,
          "stock": 150
        }
      }
    ],
    "total_items": 2,
    "total_price": 158000,
    "total_price_display": "Rp 158.000"
  }
}
```

---

### Checkout
```bash
curl -X POST http://localhost:8080/api/v1/orders/checkout \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <user_token>" \
  -d '{
    "shipping_name": "Budi Santoso",
    "shipping_phone": "081234567890",
    "shipping_address": "Jl. Merdeka No. 1, Jakarta Pusat 10110",
    "notes": "Tolong dibungkus rapi"
  }'
```

**Response (201):**
```json
{
  "success": true,
  "message": "Checkout successful, your order is being processed",
  "data": {
    "id": 1,
    "user_id": 2,
    "order_number": "ORD-20250101-A1B2C3",
    "status": "pending",
    "total_price": 158000,
    "shipping_name": "Budi Santoso",
    "shipping_phone": "081234567890",
    "shipping_address": "Jl. Merdeka No. 1, Jakarta Pusat 10110",
    "notes": "Tolong dibungkus rapi",
    "items": [
      {
        "id": 1,
        "order_id": 1,
        "book_id": 1,
        "title": "Laskar Pelangi",
        "author": "Andrea Hirata",
        "price": 79000,
        "quantity": 2,
        "subtotal": 158000
      }
    ],
    "created_at": "2025-01-01T10:30:00Z"
  }
}
```

---

### Response Error

**401 Unauthorized:**
```json
{
  "success": false,
  "message": "Authorization header is required"
}
```

**403 Forbidden:**
```json
{
  "success": false,
  "message": "Forbidden: admin access required"
}
```

**404 Not Found:**
```json
{
  "success": false,
  "message": "book not found"
}
```

**422 Validation Error:**
```json
{
  "success": false,
  "message": "Validation failed",
  "errors": {
    "email": "must be a valid email address",
    "password": "minimum length is 8 characters"
  }
}
```

---

## 🔑 Cara Menggunakan JWT Token

Setelah login/register, simpan `access_token` dan gunakan di setiap request yang membutuhkan autentikasi:

```bash
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### Cara Membuat Admin
Untuk membuat admin, Anda perlu mengubah field `role` di database secara langsung:

```sql
UPDATE users SET role = 'admin' WHERE email = 'admin@example.com';
```

Atau tambahkan di kode saat seeder/initial data:
```go
db.Create(&models.User{
    Name:     "Admin",
    Email:    "admin@bookstore.com",
    Password: hashedPassword,
    Role:     models.RoleAdmin,
})
```

---

## 🧰 Tips Development

### Menambahkan Seeder (Data Awal)
Buat file `cmd/seed/main.go`:
```go
package main

import (
    "bookstore-api/config"
    "bookstore-api/models"
    "golang.org/x/crypto/bcrypt"
)

func main() {
    cfg := config.LoadConfig()
    db := config.ConnectDatabase(cfg)

    // Buat admin
    password, _ := bcrypt.GenerateFromPassword([]byte("admin12345"), bcrypt.DefaultCost)
    db.FirstOrCreate(&models.User{}, models.User{
        Name:     "Administrator",
        Email:    "admin@bookstore.com",
        Password: string(password),
        Role:     models.RoleAdmin,
    })
}
```

Jalankan: `go run ./cmd/seed/main.go`

### Struktur Error Handling
Semua service mengembalikan `error` dengan pesan yang sudah deskriptif.
Controller mengecek pesan error untuk menentukan HTTP status code yang tepat.

---

## 📦 Dependencies

```
github.com/gin-gonic/gin        v1.10.0  ← HTTP framework
github.com/golang-jwt/jwt/v5    v5.2.1   ← JWT authentication
github.com/joho/godotenv        v1.5.1   ← .env file loader
golang.org/x/crypto             v0.27.0  ← bcrypt password hashing
gorm.io/driver/mysql            v1.5.7   ← MySQL driver untuk GORM
gorm.io/gorm                    v1.25.12 ← ORM
```
