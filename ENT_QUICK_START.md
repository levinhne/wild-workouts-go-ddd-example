# Ent ORM Integration - Quick Start Guide

## 🚀 Quick Start

### 1. Cài đặt Ent CLI

```bash
go install entgo.io/ent/cmd/ent@latest
```

### 2. Thêm Ent vào dependencies

```bash
cd internal/trainer
go get entgo.io/ent@latest
go get github.com/go-sql-driver/mysql@latest
go mod tidy
```

### 3. Generate Ent code từ schema

```bash
./scripts/ent-generate.sh trainer
```

Hoặc manually:

```bash
cd internal/trainer/adapters/ent
ent generate ./schema
```

### 4. Cấu hình Environment Variables

Thêm vào `.env`:

```bash
# Repository type: firestore (default), mysql, ent
REPOSITORY_TYPE=ent

# MySQL configuration
MYSQL_USER=root
MYSQL_PASSWORD=password
MYSQL_ADDR=localhost:3306
MYSQL_DATABASE=wild_workouts
```

### 5. Chạy với Ent

```bash
REPOSITORY_TYPE=ent docker-compose up trainer-http
```

Hoặc chạy trực tiếp:

```bash
cd internal/trainer
REPOSITORY_TYPE=ent go run main.go
```

## 📁 Files đã được tạo

1. ✅ `internal/trainer/adapters/ent/schema/hour.go` - Ent schema cho Hour entity
2. ✅ `internal/trainer/adapters/hour_ent_repository.go` - Ent repository implementation
3. ✅ `internal/trainer/service/application_ent.go` - Updated application với Ent support
4. ✅ `scripts/ent-generate.sh` - Script để generate Ent code

## 🔄 Migration từ Firestore sang Ent

### Option 1: Sử dụng song song (Recommended)

Giữ cả Firestore và Ent, chuyển đổi qua environment variable:

```bash
# Sử dụng Firestore (default)
docker-compose up trainer-http

# Sử dụng Ent
REPOSITORY_TYPE=ent docker-compose up trainer-http
```

### Option 2: Thay thế hoàn toàn

1. Update `application.go` để sử dụng Ent làm default
2. Remove Firestore dependencies (nếu không cần)
3. Update tests

## 🧪 Testing

### Test với Ent repository

```bash
cd internal/trainer
go test ./adapters -v -run TestEntHourRepository
```

### Test với SQLite in-memory (nhanh hơn)

Có thể tạo một test helper sử dụng SQLite thay vì MySQL:

```go
func NewEntClientForTesting() (*ent.Client, error) {
    return ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
}
```

## 📊 So sánh các Repository Implementations

| Feature | Firestore | MySQL (sqlx) | Ent ORM |
|---------|-----------|--------------|---------|
| Type Safety | ❌ | ❌ | ✅ |
| Code Generation | ❌ | ❌ | ✅ |
| Auto Migration | ❌ | ❌ | ✅ |
| Transactions | ✅ | ✅ | ✅ |
| Query Builder | Limited | ❌ | ✅ |
| Performance | Good | Good | Excellent |
| Learning Curve | Medium | Low | Medium |

## 🎯 Next Steps

1. ✅ Generate Ent code: `./scripts/ent-generate.sh trainer`
2. ✅ Test Ent repository với unit tests
3. ⏭️ Tạo Ent schema cho Training entity (trainings service)
4. ⏭️ Tạo Ent schema cho User entity (users service)
5. ⏭️ Add integration tests với MySQL
6. ⏭️ Update CI/CD pipeline

## ⚠️ Lưu ý quan trọng

1. **Schema Migration**: Ent tự động tạo schema khi khởi tạo client. Trong production, nên dùng migration tool riêng.

2. **Database Connection**: Nhớ close Ent client khi shutdown:
   ```go
   defer entClient.Close()
   ```

3. **Transactions**: Ent hỗ trợ transactions tốt, nhưng cần test kỹ với concurrent access.

4. **Backward Compatibility**: Code hiện tại vẫn hoạt động với Firestore. Ent là một option mới.

## 📚 Tài liệu tham khảo

- [Ent Documentation](https://entgo.io/docs/getting-started)
- [Ent Schema](https://entgo.io/docs/schema-def)
- [Ent Queries](https://entgo.io/docs/crud)
- [Ent Migrations](https://entgo.io/docs/migrate)
