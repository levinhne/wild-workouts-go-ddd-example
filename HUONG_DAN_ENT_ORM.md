# Hướng Dẫn Tích Hợp Ent ORM vào Wild Workouts

## 📋 Tổng Quan

Ent là một entity framework mạnh mẽ cho Go được phát triển bởi Facebook. Nó cung cấp:
- Type-safe queries
- Schema migration tự động
- Code generation từ schema
- Hỗ trợ nhiều database (MySQL, PostgreSQL, SQLite, Gremlin)

## 🎯 Chiến Lược Tích Hợp

Dự án hiện tại đang sử dụng Repository Pattern với các implementations:
- Firestore (NoSQL)
- MySQL (SQL với sqlx)
- Memory (cho testing)

**Đề xuất**: Tích hợp Ent ORM như một implementation mới của Repository interface, giữ nguyên domain layer và có thể chuyển đổi giữa các implementations.

---

## 📦 Bước 1: Cài Đặt Ent

### 1.1. Cài đặt Ent CLI

```bash
go install entgo.io/ent/cmd/ent@latest
```

### 1.2. Thêm Ent vào go.mod

Trong `internal/trainer/go.mod`:

```go
require (
    entgo.io/ent v0.13.0
    // ... các dependencies khác
)
```

---

## 🗄️ Bước 2: Tạo Ent Schema

### 2.1. Cấu trúc thư mục

Tạo cấu trúc sau trong `internal/trainer/adapters/ent/`:

```
internal/trainer/adapters/ent/
├── schema/
│   └── hour.go          # Hour entity schema
├── client.go            # Generated Ent client
└── ...                  # Generated files
```

### 2.2. Schema cho Hour Entity

File: `internal/trainer/adapters/ent/schema/hour.go`

```go
package schema

import (
    "time"
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
    "entgo.io/ent/schema/index"
)

// Hour holds the schema definition for the Hour entity.
type Hour struct {
    ent.Schema
}

// Fields of the Hour.
func (Hour) Fields() []ent.Field {
    return []ent.Field{
        field.Time("hour").
            Unique().
            Comment("The hour timestamp (must be full hour)"),
        field.Enum("availability").
            Values("available", "not_available", "training_scheduled").
            Default("not_available").
            Comment("Availability status of the hour"),
        field.Time("created_at").
            Default(time.Now).
            Immutable(),
        field.Time("updated_at").
            Default(time.Now).
            UpdateDefault(time.Now),
    }
}

// Indexes of the Hour.
func (Hour) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("hour").Unique(),
    }
}
```

### 2.3. Generate Ent Code

```bash
cd internal/trainer/adapters/ent
go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
```

Hoặc sử dụng script trong Makefile:

```makefile
.PHONY: ent-generate
ent-generate:
	cd internal/trainer/adapters/ent && go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
```

---

## 🔧 Bước 3: Tạo Ent Repository Implementation

### 3.1. Ent Hour Repository

File: `internal/trainer/adapters/hour_ent_repository.go`

```go
package adapters

import (
    "context"
    "time"
    
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent/hour"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
    "github.com/pkg/errors"
)

type EntHourRepository struct {
    client     *ent.Client
    hourFactory hour.Factory
}

func NewEntHourRepository(client *ent.Client, hourFactory hour.Factory) *EntHourRepository {
    if client == nil {
        panic("missing ent client")
    }
    if hourFactory.IsZero() {
        panic("missing hourFactory")
    }
    
    return &EntHourRepository{
        client:      client,
        hourFactory: hourFactory,
    }
}

func (r *EntHourRepository) GetHour(ctx context.Context, hourTime time.Time) (*hour.Hour, error) {
    entHour, err := r.client.Hour.
        Query().
        Where(hour.HourEQ(hourTime.UTC())).
        Only(ctx)
    
    if ent.IsNotFound(err) {
        // Hour doesn't exist in DB, return default not available hour
        return r.hourFactory.NewNotAvailableHour(hourTime)
    }
    if err != nil {
        return nil, errors.Wrap(err, "unable to get hour from database")
    }
    
    availability, err := hour.NewAvailabilityFromString(entHour.Availability)
    if err != nil {
        return nil, errors.Wrap(err, "invalid availability value")
    }
    
    domainHour, err := r.hourFactory.UnmarshalHourFromDatabase(
        entHour.Hour.Local(),
        availability,
    )
    if err != nil {
        return nil, errors.Wrap(err, "unable to create domain hour")
    }
    
    return domainHour, nil
}

func (r *EntHourRepository) UpdateHour(
    ctx context.Context,
    hourTime time.Time,
    updateFn func(h *hour.Hour) (*hour.Hour, error),
) error {
    return r.client.WithTx(ctx, func(tx *ent.Tx) error {
        entHour, err := tx.Hour.
            Query().
            Where(hour.HourEQ(hourTime.UTC())).
            ForUpdate().
            Only(ctx)
        
        if ent.IsNotFound(err) {
            // Create new hour if doesn't exist
            domainHour, err := r.hourFactory.NewNotAvailableHour(hourTime)
            if err != nil {
                return errors.Wrap(err, "unable to create default hour")
            }
            entHour, err = r.createEntHour(ctx, tx, domainHour)
            if err != nil {
                return errors.Wrap(err, "unable to create hour in database")
            }
        } else if err != nil {
            return errors.Wrap(err, "unable to get hour from database")
        }
        
        // Convert Ent entity to domain entity
        availability, err := hour.NewAvailabilityFromString(entHour.Availability)
        if err != nil {
            return errors.Wrap(err, "invalid availability value")
        }
        
        domainHour, err := r.hourFactory.UnmarshalHourFromDatabase(
            entHour.Hour.Local(),
            availability,
        )
        if err != nil {
            return errors.Wrap(err, "unable to create domain hour")
        }
        
        // Apply domain update
        updatedDomainHour, err := updateFn(domainHour)
        if err != nil {
            return errors.Wrap(err, "unable to update hour")
        }
        
        // Update Ent entity
        _, err = tx.Hour.
            UpdateOneID(entHour.ID).
            SetAvailability(updatedDomainHour.Availability().String()).
            SetUpdatedAt(time.Now()).
            Save(ctx)
        
        return errors.Wrap(err, "unable to save updated hour")
    })
}

func (r *EntHourRepository) createEntHour(
    ctx context.Context,
    tx *ent.Tx,
    domainHour *hour.Hour,
) (*ent.Hour, error) {
    return tx.Hour.
        Create().
        SetHour(domainHour.Time().UTC()).
        SetAvailability(domainHour.Availability().String()).
        Save(ctx)
}

// NewEntClient creates a new Ent client for MySQL
func NewEntClient(dsn string) (*ent.Client, error) {
    client, err := ent.Open("mysql", dsn)
    if err != nil {
        return nil, errors.Wrap(err, "failed opening connection to mysql")
    }
    
    // Run the auto migration tool.
    if err := client.Schema.Create(context.Background()); err != nil {
        return nil, errors.Wrap(err, "failed creating schema resources")
    }
    
    return client, nil
}
```

---

## ⚙️ Bước 4: Cập Nhật Service Layer

### 4.1. Cập nhật application.go để hỗ trợ Ent

File: `internal/trainer/service/application.go` (cập nhật)

```go
package service

import (
    "context"
    "os"
    "strings"
    
    "cloud.google.com/go/firestore"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/app"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/app/command"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/app/query"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
    "github.com/sirupsen/logrus"
)

func NewApplication(ctx context.Context) app.Application {
    factoryConfig := hour.FactoryConfig{
        MaxWeeksInTheFutureToSet: 6,
        MinUtcHour:               12,
        MaxUtcHour:               20,
    }
    
    hourFactory, err := hour.NewFactory(factoryConfig)
    if err != nil {
        panic(err)
    }
    
    datesRepository := adapters.NewDatesFirestoreRepository(
        getFirestoreClient(ctx),
        factoryConfig,
    )
    
    // Chọn repository dựa trên environment variable
    repositoryType := strings.ToLower(os.Getenv("REPOSITORY_TYPE"))
    var hourRepository hour.Repository
    
    switch repositoryType {
    case "ent", "mysql-ent":
        entClient, err := adapters.NewEntClient(buildMySQLDSN())
        if err != nil {
            panic(err)
        }
        hourRepository = adapters.NewEntHourRepository(entClient, hourFactory)
    case "mysql":
        db, err := adapters.NewMySQLConnection()
        if err != nil {
            panic(err)
        }
        hourRepository = adapters.NewMySQLHourRepository(db, hourFactory)
    case "firestore", "":
        fallthrough
    default:
        hourRepository = adapters.NewFirestoreHourRepository(
            getFirestoreClient(ctx),
            hourFactory,
        )
    }
    
    logger := logrus.NewEntry(logrus.StandardLogger())
    metricsClient := metrics.NoOp{}
    
    return app.Application{
        Commands: app.Commands{
            CancelTraining:       command.NewCancelTrainingHandler(hourRepository, logger, metricsClient),
            ScheduleTraining:     command.NewScheduleTrainingHandler(hourRepository, logger, metricsClient),
            MakeHoursAvailable:   command.NewMakeHoursAvailableHandler(hourRepository, logger, metricsClient),
            MakeHoursUnavailable: command.NewMakeHoursUnavailableHandler(hourRepository, logger, metricsClient),
        },
        Queries: app.Queries{
            HourAvailability:      query.NewHourAvailabilityHandler(hourRepository, logger, metricsClient),
            TrainerAvailableHours: query.NewAvailableHoursHandler(datesRepository, logger, metricsClient),
        },
    }
}

func getFirestoreClient(ctx context.Context) *firestore.Client {
    client, err := firestore.NewClient(ctx, os.Getenv("GCP_PROJECT"))
    if err != nil {
        panic(err)
    }
    return client
}

func buildMySQLDSN() string {
    // Build DSN từ environment variables
    // Format: user:password@tcp(host:port)/dbname?parseTime=true
    user := os.Getenv("MYSQL_USER")
    password := os.Getenv("MYSQL_PASSWORD")
    addr := os.Getenv("MYSQL_ADDR")
    database := os.Getenv("MYSQL_DATABASE")
    
    return user + ":" + password + "@tcp(" + addr + ")/" + database + "?parseTime=true"
}
```

---

## 🗄️ Bước 5: Migration Schema

### 5.1. Tạo Migration Script

File: `scripts/migrate-ent.sh`

```bash
#!/bin/bash

# Script để migrate Ent schema

cd internal/trainer/adapters/ent

# Generate Ent code
go run -mod=mod entgo.io/ent/cmd/ent generate ./schema

# Schema sẽ được tự động migrate khi khởi tạo Ent client
# (xem NewEntClient function)
```

### 5.2. Manual Migration (nếu cần)

Ent tự động tạo schema khi khởi tạo client. Nếu muốn migration riêng:

```go
// internal/trainer/adapters/ent/migrate.go
package ent

import (
    "context"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent"
)

func Migrate(ctx context.Context, client *ent.Client) error {
    return client.Schema.Create(ctx)
}
```

---

## 🧪 Bước 6: Testing với Ent

### 6.1. Test Repository

File: `internal/trainer/adapters/hour_ent_repository_test.go`

```go
package adapters

import (
    "context"
    "testing"
    "time"
    
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent"
    "github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestEntHourRepository(t *testing.T) {
    // Sử dụng SQLite in-memory cho testing
    client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
    require.NoError(t, err)
    defer client.Close()
    
    ctx := context.Background()
    
    // Create schema
    err = client.Schema.Create(ctx)
    require.NoError(t, err)
    
    factoryConfig := hour.FactoryConfig{
        MaxWeeksInTheFutureToSet: 6,
        MinUtcHour:               12,
        MaxUtcHour:               20,
    }
    
    hourFactory, err := hour.NewFactory(factoryConfig)
    require.NoError(t, err)
    
    repo := NewEntHourRepository(client, hourFactory)
    
    hourTime := time.Now().Add(24 * time.Hour).Truncate(time.Hour)
    
    // Test GetHour - should return not available by default
    h, err := repo.GetHour(ctx, hourTime)
    require.NoError(t, err)
    assert.False(t, h.IsAvailable())
    
    // Test UpdateHour
    err = repo.UpdateHour(ctx, hourTime, func(h *hour.Hour) (*hour.Hour, error) {
        return h.MakeAvailable()
    })
    require.NoError(t, err)
    
    // Verify update
    h, err = repo.GetHour(ctx, hourTime)
    require.NoError(t, err)
    assert.True(t, h.IsAvailable())
}
```

---

## 📝 Bước 7: Cập Nhật Dependencies

### 7.1. Cập nhật go.mod

Trong `internal/trainer/go.mod`:

```go
require (
    entgo.io/ent v0.13.0
    github.com/go-sql-driver/mysql v1.7.1 // Update to latest
    // ... các dependencies khác
)
```

Chạy:
```bash
cd internal/trainer
go mod tidy
```

---

## 🚀 Bước 8: Sử Dụng

### 8.1. Environment Variables

Thêm vào `.env`:

```bash
# Repository type: firestore, mysql, ent
REPOSITORY_TYPE=ent

# MySQL configuration (cho Ent)
MYSQL_USER=root
MYSQL_PASSWORD=password
MYSQL_ADDR=localhost:3306
MYSQL_DATABASE=wild_workouts
```

### 8.2. Chạy với Ent

```bash
REPOSITORY_TYPE=ent docker-compose up trainer-http
```

---

## 🎯 Lợi Ích của Ent ORM

1. **Type Safety**: Compile-time type checking cho queries
2. **Code Generation**: Tự động generate code từ schema
3. **Migration**: Tự động tạo và cập nhật schema
4. **Performance**: Optimized queries với eager loading
5. **Developer Experience**: IntelliSense và autocomplete tốt

---

## 🔄 Migration Path

### Option 1: Song Song (Recommended)
- Giữ Firestore và MySQL implementations
- Thêm Ent như một option mới
- Cho phép chuyển đổi qua environment variable

### Option 2: Thay Thế Dần
- Bắt đầu với Trainer service
- Sau đó migrate Trainings và Users services
- Giữ Firestore cho backward compatibility

### Option 3: Hybrid
- Ent cho các queries phức tạp
- Firestore cho simple CRUD
- MySQL cho reporting

---

## 📚 Tài Liệu Tham Khảo

- [Ent Documentation](https://entgo.io/docs/getting-started)
- [Ent Schema](https://entgo.io/docs/schema-def)
- [Ent Queries](https://entgo.io/docs/crud)
- [Ent Migrations](https://entgo.io/docs/migrate)

---

## ⚠️ Lưu Ý

1. **Schema Changes**: Ent tự động migrate, nhưng cần cẩn thận với production data
2. **Transactions**: Ent hỗ trợ transactions tốt, nhưng cần test kỹ
3. **Performance**: Ent có thể khác với raw SQL, nên benchmark
4. **Backward Compatibility**: Giữ các repository implementations cũ để dễ rollback

---

## 🎓 Next Steps

1. ✅ Tạo Ent schema cho Hour entity
2. ✅ Implement Ent repository
3. ✅ Add tests
4. ⏭️ Tạo Ent schema cho Training entity (trainings service)
5. ⏭️ Tạo Ent schema cho User entity (users service)
6. ⏭️ Add migration scripts
7. ⏭️ Update CI/CD để test với Ent
