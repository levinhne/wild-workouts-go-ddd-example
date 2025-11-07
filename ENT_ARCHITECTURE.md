# Vị Trí Ent ORM Trong Kiến Trúc

## ✅ Đúng: Ent trong Adapter Layer

Theo **Clean Architecture** và **DDD**, Ent ORM nên được đặt trong **Adapter Layer** (Infrastructure Layer).

## 🏗️ Kiến Trúc Hiện Tại

```
┌─────────────────────────────────────────┐
│         Domain Layer                    │  ← Business Logic
│  ┌───────────────────────────────────┐ │
│  │ hour.Repository (interface)       │ │  ← Interface định nghĩa ở đây
│  └───────────────────────────────────┘ │
└─────────────────────────────────────────┘
                    ↑
                    │ implements
                    │
┌─────────────────────────────────────────┐
│      Adapter Layer (Infrastructure)     │  ← Implementations ở đây
│  ┌───────────────────────────────────┐ │
│  │ FirestoreHourRepository           │ │  ← Firestore implementation
│  ├───────────────────────────────────┤ │
│  │ MySQLHourRepository                │ │  ← MySQL (sqlx) implementation
│  ├───────────────────────────────────┤ │
│  │ EntHourRepository                  │ │  ← Ent ORM implementation ✅
│  └───────────────────────────────────┘ │
│                                         │
│  ┌───────────────────────────────────┐ │
│  │ ent/                              │ │  ← Ent generated code
│  │   ├── schema/hour.go              │ │
│  │   ├── hour.go (generated)         │ │
│  │   └── ...                         │ │
│  └───────────────────────────────────┘ │
└─────────────────────────────────────────┘
```

## 📁 Cấu Trúc Thư Mục Đúng

```
internal/trainer/
├── domain/
│   └── hour/
│       ├── hour.go                    ← Domain entity
│       ├── repository.go              ← Repository INTERFACE (domain layer)
│       └── availability.go
│
├── adapters/                          ← Infrastructure/Adapter layer
│   ├── hour_firestore_repository.go  ← Firestore implementation
│   ├── hour_mysql_repository.go      ← MySQL (sqlx) implementation
│   ├── hour_ent_repository.go        ← Ent ORM implementation ✅
│   │
│   └── ent/                           ← Ent code ở đây ✅
│       ├── schema/
│       │   └── hour.go                ← Ent schema definition
│       ├── hour.go                    ← Generated Ent code
│       ├── client.go                  ← Generated Ent client
│       └── ...
│
└── app/
    └── command/
        └── ...
```

## 🎯 Tại Sao Ent Ở Adapter Layer?

### 1. **Dependency Rule (Clean Architecture)**
```
Domain Layer (inner) 
    → KHÔNG phụ thuộc vào 
        → Adapter Layer (outer)
```

- Domain layer chỉ biết về **interface** `hour.Repository`
- Domain layer **KHÔNG** biết về Ent, Firestore, hay MySQL
- Adapter layer implement interface đó

### 2. **Separation of Concerns**
- **Domain Layer**: Business logic, domain rules
- **Adapter Layer**: Technical details (database, ORM, external APIs)

### 3. **Dễ Thay Đổi**
- Có thể thay Ent bằng Firestore, MySQL, hoặc bất kỳ implementation nào
- Domain layer không cần thay đổi
- Chỉ cần thay implementation trong adapter layer

## ✅ Cách Tổ Chức Code Hiện Tại

### Domain Layer (`domain/hour/repository.go`)
```go
// Domain layer chỉ định nghĩa INTERFACE
// KHÔNG import Ent, Firestore, hay bất kỳ implementation nào

package hour

type Repository interface {
    GetHour(ctx context.Context, hourTime time.Time) (*Hour, error)
    UpdateHour(ctx context.Context, hourTime time.Time, updateFn func(h *Hour) (*Hour, error)) error
}
```

### Adapter Layer (`adapters/hour_ent_repository.go`)
```go
// Adapter layer IMPLEMENT interface từ domain layer
// Có thể import Ent, Firestore, MySQL, etc.

package adapters

import (
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
)

// EntHourRepository implements hour.Repository
type EntHourRepository struct {
    client      *ent.Client  // ← Ent client ở đây
    hourFactory hour.Factory
}

func (r *EntHourRepository) GetHour(ctx context.Context, hourTime time.Time) (*hour.Hour, error) {
    // Sử dụng Ent để query database
    entHour, err := r.client.Hour.Query()...
    // Convert Ent entity → Domain entity
    return domainHour, nil
}
```

## 🔄 Luồng Dependency

```
Application Layer
    ↓ uses
Domain Layer (Repository interface)
    ↑ implements
Adapter Layer
    ├── EntHourRepository      ← Ent ở đây ✅
    ├── FirestoreHourRepository
    └── MySQLHourRepository
```

## 📝 Tóm Tắt

| Layer | Chứa Gì | Ent Ở Đâu? |
|-------|---------|------------|
| **Domain** | Business logic, Interfaces | ❌ KHÔNG |
| **Application** | Use cases, Commands, Queries | ❌ KHÔNG |
| **Adapter** | Implementations, External libs | ✅ CÓ - Ent ở đây |
| **Ports** | HTTP/gRPC handlers | ❌ KHÔNG |

## ✅ Kết Luận

**Ent ORM nên được đặt trong `adapters/` layer** vì:
1. ✅ Tuân thủ Clean Architecture
2. ✅ Domain layer không phụ thuộc vào Ent
3. ✅ Dễ thay đổi implementation
4. ✅ Dễ test (có thể mock repository interface)
5. ✅ Giữ nguyên cấu trúc hiện tại của dự án

Cấu trúc hiện tại của bạn đã đúng! 🎉
