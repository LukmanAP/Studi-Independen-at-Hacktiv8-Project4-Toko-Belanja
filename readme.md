# Toko Belanja Golang (Hacktiv8 Final Project 4)

Sebuah REST API e-commerce sederhana yang dibangun dengan Go (Gin) dan PostgreSQL. Mendukung autentikasi JWT, otorisasi admin, validasi payload, dan transaksi pembelian dengan aturan bisnis lengkap.

## Teknologi
- Go 1.23+
- Gin (HTTP Framework)
- PostgreSQL
- JWT (github.com/golang-jwt/jwt/v5)
- go-playground/validator (validasi payload)
- Swaggo (Swagger UI & generator)

## Arsitektur
Project menggunakan layered architecture:
- handler: HTTP handlers (Gin)
- service: business logic
- repository: akses database (SQL)
- dto: request/response structs
- entity: model domain
- infrastructure: config & database
- pkg: helper, middleware, error wrapper

## Skema Database
Tabel utama:
- users: id, full_name, email (unique), password (hash), role ("customer"/"admin"), balance, timestamps
- categories: id, type, sold_product_amount, timestamps
- products: id, title, price, stock, category_id (FK categories), timestamps
- transaction_histories: id, product_id (FK products), user_id (FK users), quantity, total_price, timestamps

Seeder Admin:
- Email: admin@mail.com
- Password: admin123
- Role: admin

## Environment Variables
Gunakan .env (lihat .env-example):
- DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, DB_DIALECT
- JWT_SECRET_KEY
- PORT (default 8080)

## Menjalankan Aplikasi
1. Pastikan PostgreSQL berjalan dan kredensial sesuai .env
2. Install dependencies:
   go mod download
3. Jalankan server:
   go run .
4. Swagger UI:
   Buka http://localhost:8080/swagger/index.html

## Autentikasi & Otorisasi
- JWT digunakan untuk autentikasi. Token diberikan saat login.
- Middleware Authentication memverifikasi token.
- Middleware AdminAuthorization memastikan role admin untuk endpoint admin.

## Aturan Bisnis Kunci
- Top Up: tidak boleh melebihi total saldo 100.000.000.
- Produk: stok minimal 5 (tidak boleh membuat transaksi yang menjadikan stok < 5).
- Transaksi Pembelian:
  - Cek saldo user >= total harga (price * quantity)
  - Kurangi saldo user
  - Kurangi stok produk
  - Tambah sold_product_amount pada kategori produk
  - Catat transaction_history
  - Semua operasi dijalankan dalam satu DB transaction (atomic)

## Endpoint
Base Path: /

### Users
- POST /users/register
  - Request: dto.NewUserRequest
  - Response: dto.NewUserResponse
- POST /users/login
  - Request: dto.LoginRequest
  - Response: dto.LoginResponse
- PATCH /users/topup (BearerAuth)
  - Request: dto.TopUpRequest
  - Response: dto.TopUpResponse

### Categories (Admin Only, BearerAuth)
- POST /categories/
  - Request: dto.NewCategoryRequest
  - Response: dto.NewCategoryResponse
- GET /categories/
  - Response: []dto.GetCategoriesWithProducts
- PATCH /categories/{categoryId}
  - Request: dto.NewCategoryRequest
  - Response: dto.UpdateCategoryResponse
- DELETE /categories/{categoryId}
  - Response: { message: string }

### Products
- GET /products/ (BearerAuth)
  - Response: []dto.GetProduct
- POST /products/ (Admin Only, BearerAuth)
  - Request: dto.NewProductRequest
  - Response: dto.NewProductResponse
- PUT /products/{productId} (Admin Only, BearerAuth)
  - Request: dto.UpdateProductRequest
  - Response: dto.UpdateProductResponse
- DELETE /products/{productId} (Admin Only, BearerAuth)
  - Response: dto.DeleteProductsResponse

### Transactions
- POST /transactions/ (BearerAuth)
  - Request: dto.NewTransactionHistoryRequest
  - Response: dto.TransactionHistoryBill
- GET /transactions/my-transactions (BearerAuth)
  - Response: []dto.GetTransactionUser
- GET /transactions/user-transactions (Admin Only, BearerAuth)
  - Response: []dto.GetTransactionAdmin

## Swagger
- Anotasi Swagger ditambahkan di handlers dan main.go.
- Generate docs dengan:
  - Install CLI: go install github.com/swaggo/swag/cmd/swag@latest
  - Jalankan: swag init -g ./main.go -o ./docs
- Akses UI: /swagger/index.html

## Contoh Payload
- Register:
  {
    "full_name": "John Doe",
    "email": "john@mail.com",
    "password": "secret123"
  }
- Login:
  {
    "email": "john@mail.com",
    "password": "secret123"
  }
- Top Up:
  {
    "balance": 50000
  }
- New Category:
  {
    "type": "Gadget"
  }
- New Product:
  {
    "title": "Mouse Gaming",
    "price": 150000,
    "stock": 10,
    "category_id": 1
  }
- Update Product:
  {
    "title": "Mouse Gaming RGB",
    "price": 175000,
    "stock": 12
  }
- New Transaction:
  {
    "product_id": 1,
    "quantity": 2
  }

## Jalur Kode Penting
- Entry: <mcfile name="main.go" path="d:\learn go\hacktivate\finalProject4\main.go"></mcfile>
- Routing & Swagger: <mcfile name="app.go" path="d:\learn go\hacktivate\finalProject4\handler\app.go"></mcfile>
- Middleware: <mcfolder name="middleware" path="d:\learn go\hacktivate\finalProject4\pkg\middleware"></mcfolder>
- Validasi: <mcfile name="validation.go" path="d:\learn go\hacktivate\finalProject4\pkg\helpers\validation.go"></mcfile>
- Error Wrapper: <mcfile name="err.go" path="d:\learn go\hacktivate\finalProject4\pkg\errs\err.go"></mcfile>
- DB & Seeder: <mcfolder name="database" path="d:\learn go\hacktivate\finalProject4\infrastructure\database"></mcfolder>
- Repositori: <mcfolder name="repository" path="d:\learn go\hacktivate\finalProject4\repository"></mcfolder>
- Services: <mcfolder name="service" path="d:\learn go\hacktivate\finalProject4\service"></mcfolder>
- DTOs: <mcfolder name="dto" path="d:\learn go\hacktivate\finalProject4\dto"></mcfolder>

## Testing Cepat
- Seed admin otomatis: admin@mail.com / admin123
- Alur coba:
  1) Register user baru, lalu login.
  2) Topup saldo, pastikan tidak melebihi limit.
  3) Buat kategori dan produk (pakai token admin).
  4) Lakukan transaksi pembelian.
  5) Cek my-transactions.

## Lisensi
Proyek ini untuk keperluan pembelajaran.