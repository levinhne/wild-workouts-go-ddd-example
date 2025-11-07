# Phân Tích Dự Án Wild Workouts

## 📋 Tổng Quan

**Wild Workouts** là một dự án ví dụ về **Domain-Driven Design (DDD)** trong Go, được thiết kế để minh họa cách xây dựng ứng dụng Go dễ phát triển, bảo trì và mở rộng trong dài hạn.

### Mục Đích
- Ứng dụng quản lý lịch tập luyện với trainer
- Người dùng có thể đặt lịch, hủy, và yêu cầu đổi lịch tập
- Trainer quản lý lịch trống và chấp nhận/từ chối yêu cầu đổi lịch

---

## 🏗️ Kiến Trúc Tổng Thể

### 1. Kiến Trúc Microservices

Dự án được chia thành **3 microservices chính**:

#### a) **Trainer Service** (`internal/trainer/`)
- **Chức năng**: Quản lý lịch trống của trainer
- **Ports**: 
  - HTTP (port 3000)
  - gRPC (port 3010)
- **Domain**: Quản lý `Hour` (giờ tập) với các trạng thái:
  - `Available` - Có sẵn
  - `NotAvailable` - Không có sẵn
  - `Scheduled` - Đã được đặt
  - `Canceled` - Đã hủy

#### b) **Trainings Service** (`internal/trainings/`)
- **Chức năng**: Quản lý các buổi tập đã được đặt
- **Port**: HTTP (port 3001)
- **Domain**: Quản lý `Training` với các tính năng:
  - Đặt lịch tập
  - Hủy tập
  - Yêu cầu đổi lịch
  - Chấp nhận/từ chối đổi lịch
- **Tích hợp**: Giao tiếp với Trainer và Users service qua gRPC

#### c) **Users Service** (`internal/users/`)
- **Chức năng**: Quản lý thông tin người dùng và số dư tập luyện
- **Ports**:
  - HTTP (port 3002)
  - gRPC (port 3020)
- **Chức năng chính**:
  - Quản lý số dư tập luyện (training balance)
  - Cập nhật số dư khi đặt/hủy tập

### 2. Frontend (`web/`)
- **Framework**: Vue.js 2.6
- **UI Components**: Bootstrap 4, FullCalendar
- **Authentication**: Firebase Auth
- **Port**: 8080

---

## 🎯 Kiến Trúc Phần Mềm

### 1. **Clean Architecture + DDD**

Dự án áp dụng Clean Architecture với các lớp:

```
┌─────────────────────────────────────┐
│         Ports (Interfaces)          │  ← HTTP/gRPC handlers
├─────────────────────────────────────┤
│         Application Layer            │  ← Commands & Queries (CQRS)
├─────────────────────────────────────┤
│         Domain Layer                 │  ← Business logic & entities
├─────────────────────────────────────┤
│         Adapters (Infrastructure)    │  ← Repositories, External APIs
└─────────────────────────────────────┘
```

### 2. **CQRS Pattern (Command Query Responsibility Segregation)**

Mỗi service tách biệt **Commands** (thay đổi trạng thái) và **Queries** (đọc dữ liệu):

**Trainer Service:**
- **Commands**: 
  - `ScheduleTraining` - Đặt lịch tập
  - `CancelTraining` - Hủy tập
  - `MakeHoursAvailable` - Đánh dấu giờ trống
  - `MakeHoursUnavailable` - Đánh dấu giờ không trống
- **Queries**:
  - `HourAvailability` - Kiểm tra giờ có sẵn không
  - `TrainerAvailableHours` - Lấy danh sách giờ trống

**Trainings Service:**
- **Commands**:
  - `ScheduleTraining` - Đặt lịch tập
  - `CancelTraining` - Hủy tập
  - `RequestTrainingReschedule` - Yêu cầu đổi lịch
  - `RescheduleTraining` - Đổi lịch
  - `ApproveTrainingReschedule` - Chấp nhận đổi lịch
  - `RejectTrainingReschedule` - Từ chối đổi lịch
- **Queries**:
  - `AllTrainings` - Lấy tất cả buổi tập
  - `TrainingsForUser` - Lấy buổi tập của user

### 3. **Repository Pattern**

Mỗi domain entity có repository interface trong domain layer:
- `hour.Repository` - Trainer service
- `training.Repository` - Trainings service

Các implementation trong `adapters/`:
- Firestore repositories
- MySQL repositories (cho trainer)
- Memory repositories (cho testing)

### 4. **Decorator Pattern**

Sử dụng decorators để thêm cross-cutting concerns:
- **Logging Decorator**: Ghi log cho mọi command/query
- **Metrics Decorator**: Thu thập metrics
- Được áp dụng tự động trong `ApplyCommandDecorators` và `ApplyQueryDecorators`

---

## 🗄️ Cơ Sở Dữ Liệu

### 1. **Firestore** (NoSQL)
- Sử dụng cho: Trainer, Trainings, Users services
- Emulator chạy trên port 4000 (local development)

### 2. **MySQL/MariaDB**
- Sử dụng cho: Trainer service (có repository MySQL)
- Schema: `sql/schema.sql`
- Port: 3306

### 3. **Lưu ý**
- Dự án hỗ trợ nhiều loại database để minh họa tính linh hoạt của Repository Pattern

---

## 🔌 Giao Tiếp Giữa Các Services

### 1. **gRPC**
- Trainer Service ↔ Trainings Service
- Users Service ↔ Trainings Service
- Protocol Buffers definitions trong `api/protobuf/`

### 2. **HTTP REST API**
- OpenAPI/Swagger definitions trong `api/openapi/`
- Code generation từ OpenAPI specs
- Tất cả services đều có HTTP endpoints

### 3. **Service Discovery**
- Sử dụng environment variables để cấu hình
- Client code trong `internal/common/client/`

---

## 🔐 Xác Thực & Bảo Mật

### 1. **Firebase Authentication**
- Email/Password authentication
- JWT tokens
- Middleware trong `internal/common/auth/`

### 2. **Authorization**
- User context được truyền qua gRPC metadata
- HTTP middleware xác thực JWT

---

## 🧪 Testing

### 1. **Component Tests**
- `component_test.go` trong mỗi service
- Sử dụng Firestore emulator
- Test với database thực

### 2. **Unit Tests**
- Domain logic tests (ví dụ: `hour_test.go`, `training_test.go`)
- Repository tests với memory implementations

### 3. **E2E Tests**
- Trong `internal/common/tests/`
- Test toàn bộ flow qua HTTP/gRPC

---

## 🚀 Deployment

### 1. **Docker**
- Multi-stage Dockerfiles trong `docker/`
- Docker Compose cho local development
- Separate Dockerfiles cho production (`docker/app-prod/`)

### 2. **Google Cloud Platform**
- **Cloud Run**: Chạy các Go services
- **Firebase**: Authentication và Firestore
- **Cloud Build**: CI/CD pipeline (`cloudbuild.yaml`)
- **Terraform**: Infrastructure as Code (`terraform/`)

### 3. **CI/CD**
- Cloud Build tự động build và deploy
- Scripts trong `scripts/`:
  - `build-docker.sh` - Build Docker images
  - `deploy.sh` - Deploy services
  - `test.sh` - Run tests

---

## 📦 Cấu Trúc Module

### Go Workspace (`go.work`)
Dự án sử dụng Go Workspace để quản lý multiple modules:
```
- . (root)
- ./internal/common
- ./internal/trainer
- ./internal/trainings
- ./internal/users
- ./tools/c4
```

### Module `common`
Chứa các thành phần dùng chung:
- **auth/**: Authentication middleware
- **client/**: gRPC và HTTP clients
- **decorator/**: Command/Query decorators
- **errors/**: Custom error types
- **genproto/**: Generated gRPC code
- **logs/**: Logging utilities
- **server/**: HTTP và gRPC server setup
- **tests/**: Test utilities

---

## 🛠️ Development Tools

### 1. **Code Generation**
- **OpenAPI → Go**: Generate HTTP handlers và types
- **Protobuf → Go**: Generate gRPC code
- Scripts trong `scripts/`:
  - `openapi-http.sh` - Generate HTTP code
  - `openapi-js.sh` - Generate JavaScript clients
  - `proto.sh` - Generate gRPC code

### 2. **Linting & Formatting**
- `go-cleanarch`: Kiểm tra Clean Architecture rules
- `goimports`: Format imports
- Scripts trong `scripts/lint.sh`

### 3. **C4 Diagrams**
- Tool trong `tools/c4/` để generate architecture diagrams
- Output: PlantUML và PNG files

---

## 📊 Luồng Hoạt Động Chính

### 1. **Đặt Lịch Tập**
```
User (Frontend) 
  → Trainings Service (HTTP)
    → Trainer Service (gRPC) - Kiểm tra giờ có sẵn
    → Users Service (gRPC) - Trừ số dư
    → Lưu Training vào Firestore
```

### 2. **Hủy Tập**
```
User (Frontend)
  → Trainings Service (HTTP)
    → Trainer Service (gRPC) - Đánh dấu giờ trống lại
    → Users Service (gRPC) - Hoàn lại số dư
    → Cập nhật Training status
```

### 3. **Yêu Cầu Đổi Lịch**
```
User (Frontend)
  → Trainings Service (HTTP)
    → Trainer Service (gRPC) - Kiểm tra giờ mới có sẵn
    → Cập nhật Training với proposedNewTime
```

---

## 🎓 Điểm Mạnh Của Kiến Trúc

1. **Tách Biệt Rõ Ràng**: Domain logic tách biệt hoàn toàn khỏi infrastructure
2. **Dễ Test**: Domain logic có thể test độc lập
3. **Linh Hoạt**: Dễ dàng thay đổi database hoặc transport layer
4. **Scalable**: Microservices có thể scale độc lập
5. **Maintainable**: Code được tổ chức rõ ràng, dễ hiểu

---

## 🔍 Các Pattern & Principles Được Áp Dụng

1. **Domain-Driven Design (DDD)**
   - Rich domain models
   - Value objects (Availability)
   - Domain events (có thể mở rộng)

2. **Clean Architecture**
   - Dependency rule: Inner layers không phụ thuộc outer layers
   - Interfaces trong domain layer

3. **CQRS**
   - Tách biệt Commands và Queries
   - Tối ưu cho từng use case

4. **Repository Pattern**
   - Abstraction cho data access
   - Dễ test và thay đổi database

5. **Decorator Pattern**
   - Cross-cutting concerns (logging, metrics)

6. **Factory Pattern**
   - Domain entities được tạo qua Factory với validation

---

## 📝 Ghi Chú Quan Trọng

- Dự án này là **example project** để học DDD và Clean Architecture
- Code đang trong quá trình refactoring (theo README)
- Không phải production-ready code, nhưng là ví dụ tốt về best practices
- Có nhiều bài viết kèm theo giải thích từng bước refactoring

---

## 🚦 Cách Chạy Dự Án

### Local Development
```bash
docker-compose up
```

Services sẽ chạy trên:
- Web: http://localhost:8080
- Trainer HTTP: http://localhost:3000
- Trainer gRPC: localhost:3010
- Trainings HTTP: http://localhost:3001
- Users HTTP: http://localhost:3002
- Users gRPC: localhost:3020
- Firestore Emulator: http://localhost:4000

### Testing
```bash
make test
```

### Code Generation
```bash
make openapi  # Generate OpenAPI code
make proto    # Generate Protobuf code
```

---

## 📚 Tài Liệu Tham Khảo

Dự án có kèm theo nhiều bài viết chi tiết về:
- DDD trong Go
- Clean Architecture
- CQRS
- Microservices testing
- Repository pattern
- Và nhiều chủ đề khác

Xem README.md để biết danh sách đầy đủ các bài viết.
