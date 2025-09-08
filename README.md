# Golang School POS - Admin Dashboard

Sistem POS (Point of Sale) admin dashboard untuk les baca yang dibangun menggunakan Go/Golang dengan Clean Architecture.

## 🏗️ Struktur Proyek

```
golang-school/
├── cmd/
│   └── main.go                 # Entry point aplikasi
├── config/
│   ├── app.go                  # Konfigurasi aplikasi
│   ├── gorm.go                 # Konfigurasi database
│   ├── server.go               # Konfigurasi server
│   ├── validator.go            # Validasi
│   └── viper.go                # Konfigurasi dengan Viper
├── entity/                     # Entity Layer (Request/Response)
│   ├── student_entity.go
│   ├── course_entity.go
│   ├── enrollment_entity.go
│   ├── payment_entity.go
│   └── user_entity.go
├── http/
│   ├── controller/             # HTTP Controllers
│   │   └── student_controller.go
│   ├── middleware/             # HTTP Middleware
│   │   ├── auth.go
│   │   └── cors.go
│   └── route/                  # Route definitions
│       └── route.go
├── models/                     # Database Models (GORM)
│   ├── student_model.go
│   ├── course_model.go
│   ├── enrollment_model.go
│   ├── payment_model.go
│   └── user_model.go
├── repository/                 # Repository Interfaces
│   ├── student_repository.go
│   ├── course_repository.go
│   ├── enrollment_repository.go
│   ├── payment_repository.go
│   └── user_repository.go
├── usecase/                    # Business Logic
│   └── student_usecase.go
├── config.yaml                 # Konfigurasi aplikasi
├── go.mod                      # Go modules
└── README.md                   # Dokumentasi
```

## 🏗️ Clean Architecture Layers

### 1. **Entity Layer** (`entity/`)
- **Request/Response DTOs**: Data Transfer Objects untuk API
- **Validation**: Binding tags untuk input validation
- **Separation**: Memisahkan domain logic dari database models

### 2. **Models Layer** (`models/`)
- **Database Models**: GORM models dengan tags
- **Database Logic**: Hooks, relationships, constraints
- **Naming**: `*_model.go` untuk konsistensi

### 3. **Repository Layer** (`repository/`)
- **Interfaces**: Kontrak untuk data access
- **Abstraction**: Memisahkan business logic dari data access
- **Dependency**: Menggunakan entity, bukan models

### 4. **Use Case Layer** (`usecase/`)
- **Business Logic**: Rules dan validasi
- **Orchestration**: Koordinasi antar repository
- **Entity Handling**: Menggunakan entity untuk input/output

### 5. **HTTP Layer** (`http/`)
- **Controllers**: Handle HTTP requests
- **Middleware**: Auth, CORS, validation
- **Routes**: API endpoint definitions

### 6. **Config Layer** (`config/`)
- **Infrastructure**: Database, server, app config
- **Environment**: Viper + environment variables
- **Validation**: Input validation setup

## 🚀 Fitur Utama

### **✅ Manajemen Siswa**
- CRUD operations dengan entity validation
- Search functionality
- Data validation dengan binding tags

### **✅ Manajemen Kursus**
- CRUD operations
- Level categorization (beginner, intermediate, advanced)
- Price management

### **✅ Sistem Pendaftaran**
- Student-course enrollment
- Discount calculation
- Status tracking

### **✅ Sistem Pembayaran**
- Multiple payment methods (cash, transfer, card)
- Payment status tracking
- Revenue reporting

### **✅ Authentication & Authorization**
- JWT-based authentication
- Role-based access control
- Middleware protection

## 🛠️ Teknologi Stack

- **Framework**: Gin (HTTP)
- **Database**: SQLite + GORM
- **Authentication**: JWT
- **Configuration**: Viper + Environment Variables
- **Validation**: Gin binding + Custom validation
- **Architecture**: Clean Architecture

## 📋 Prerequisites

- Go 1.24.1 atau lebih baru
- Git

## 🔧 Instalasi

1. **Clone repository**
   ```bash
   git clone <repository-url>
   cd golang-school
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Setup environment variables**
   ```bash
   # Copy .env.example to .env (if exists)
   cp .env.example .env
   ```

4. **Run aplikasi**
   ```bash
   go run cmd/main.go
   ```

5. **Akses aplikasi**
   - API: http://localhost:8080
   - Health Check: http://localhost:8080/health
   - API Documentation: http://localhost:8080/api/v1

## 📚 API Endpoints

### Students
- `GET /api/v1/students` - Get all students
- `GET /api/v1/students/:id` - Get student by ID
- `GET /api/v1/students/search?q=query` - Search students
- `POST /api/v1/students` - Create new student
- `PUT /api/v1/students/:id` - Update student
- `DELETE /api/v1/students/:id` - Delete student

### Courses (TODO)
- `GET /api/v1/courses` - Get all courses
- `GET /api/v1/courses/:id` - Get course by ID
- `POST /api/v1/courses` - Create new course
- `PUT /api/v1/courses/:id` - Update course
- `DELETE /api/v1/courses/:id` - Delete course

### Enrollments (TODO)
- `GET /api/v1/enrollments` - Get all enrollments
- `GET /api/v1/enrollments/:id` - Get enrollment by ID
- `POST /api/v1/enrollments` - Create new enrollment
- `PUT /api/v1/enrollments/:id` - Update enrollment
- `DELETE /api/v1/enrollments/:id` - Delete enrollment

### Payments (TODO)
- `GET /api/v1/payments` - Get all payments
- `GET /api/v1/payments/:id` - Get payment by ID
- `POST /api/v1/payments` - Create new payment
- `PUT /api/v1/payments/:id` - Update payment
- `DELETE /api/v1/payments/:id` - Delete payment

## 🔐 Authentication

API menggunakan JWT untuk authentication. Untuk mengakses protected endpoints:

1. Login untuk mendapatkan token
2. Include token di header: `Authorization: Bearer <token>`

## 📊 Database Schema

```sql
-- Students table
CREATE TABLE students (
    id UUID PRIMARY KEY,
    name VARCHAR NOT NULL,
    email VARCHAR UNIQUE NOT NULL,
    phone VARCHAR,
    address TEXT,
    birth_date TIMESTAMP,
    grade VARCHAR,
    parent_name VARCHAR,
    parent_phone VARCHAR,
    status VARCHAR DEFAULT 'active',
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Courses table
CREATE TABLE courses (
    id UUID PRIMARY KEY,
    name VARCHAR NOT NULL,
    description TEXT,
    price DECIMAL NOT NULL,
    duration INTEGER,
    level VARCHAR,
    status VARCHAR DEFAULT 'active',
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Enrollments table
CREATE TABLE enrollments (
    id UUID PRIMARY KEY,
    student_id UUID REFERENCES students(id),
    course_id UUID REFERENCES courses(id),
    start_date TIMESTAMP,
    end_date TIMESTAMP,
    status VARCHAR DEFAULT 'active',
    amount DECIMAL,
    discount DECIMAL DEFAULT 0,
    total DECIMAL,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Payments table
CREATE TABLE payments (
    id UUID PRIMARY KEY,
    enrollment_id UUID REFERENCES enrollments(id),
    amount DECIMAL NOT NULL,
    payment_method VARCHAR,
    payment_date TIMESTAMP,
    status VARCHAR DEFAULT 'pending',
    reference VARCHAR,
    notes TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./usecase -v
```

## 📝 TODO

- [ ] Implement repository layer dengan GORM
- [ ] Add remaining use cases
- [ ] Add remaining controllers
- [ ] Add authentication endpoints
- [ ] Add comprehensive tests
- [ ] Add API documentation (Swagger)
- [ ] Add logging
- [ ] Add error handling middleware
- [ ] Add rate limiting
- [ ] Add database migrations
- [ ] Add seeders
- [ ] Add frontend dashboard

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 📞 Support

Jika ada pertanyaan atau masalah, silakan buat issue di repository ini. 