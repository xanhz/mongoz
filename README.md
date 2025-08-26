# MongoZ - Type-Safe MongoDB Query Builder for Go

MongoZ is a modern, type-safe MongoDB query builder for Go that provides a fluent interface for building complex MongoDB queries with compile-time type safety, comprehensive query operations, and a powerful hooks system for cross-cutting concerns like logging, validation, and auditing.

## Installation

```bash
go get github.com/xanhz/mongoz
```

## Table of Contents

- [Quick Start](#quick-start)
- [Repository Configuration](#repository-configuration)
- [Repository Interface](#repository-interface)
- [Hooks System](#hooks-system)
- [Filter Builder](#filter-builder)
- [Update Builder](#update-builder)
- [Query Examples](#query-examples)
- [Advanced Usage](#advanced-usage)
- [Testing](#testing)

## Quick Start

### Basic Setup

```go
package main

import (
    "context"
    "log"

    "github.com/xanhz/mongoz"
    "github.com/xanhz/mongoz/hooks"
    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
)

type User struct {
    ID    string `bson:"_id,omitempty"`
    Name  string `bson:"name"`
    Email string `bson:"email"`
    Age   int    `bson:"age"`
}

func main() {
    // Connect to MongoDB
    client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect(context.Background())

    // Create hook manager
    hook := hooks.New()

    // Create repository
    repo := mongoz.NewRepository[User](mongoz.Config{
        Client:         client,
        Hook:           hook,
        DBName:         "test",
        CollectionName: "users",
    })

    // Now you can use the repository
    users, err := repo.Find().
        Where(bson.M{"age": bson.M{"$gte": 18}}).
        Limit(10).
        Exec(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    for _, user := range users {
        fmt.Printf("User: %s (%s)\n", user.Name, user.Email)
    }
}
```

## Repository Configuration

The repository is configured using the `Config` struct:

```go
type Config struct {
    Client         *mongo.Client      // MongoDB client instance (required)
    Hook           *hooks.HookManager // Hook manager for pre/post operation hooks (optional)
    DBName         string             // Database name (required)
    CollectionName string             // Collection name (required)
}
```

### Basic Configuration

```go
// Configuration with hooks
repo := mongoz.NewRepository[User](mongoz.Config{
    Client:         client,
    Hook:           hook,    // Optional: for pre/post operation hooks
    DBName:         "myapp",
    CollectionName: "users",
})

// Configuration without hooks
repo := mongoz.NewRepository[User](mongoz.Config{
    Client:         client,
    Hook:           nil,            // or simply omit this field
    DBName:         "myapp",
    CollectionName: "users",
})
```

## Repository Interface

The repository provides a generic interface for MongoDB operations:

```go
type IRepository[T any] interface {
    DBName() string
    CollectionName() string
    StartSession(opts ...options.Lister[options.SessionOptions]) (*mongo.Session, error)

    // Query operations
    Aggregate() *queries.AggregateQuery
    Find() *queries.FindQuery[T]
    FindOne() *queries.FindOneQuery[T]
    FindOneAndUpdate() *queries.FindOneAndUpdateQuery[T]
    FindOneAndDelete() *queries.FindOneAndDeleteQuery[T]
    Count() *queries.CountQuery

    // Write operations
    InsertOne() *queries.InsertOneQuery[T]
    InsertMany() *queries.InsertManyQuery[T]
    UpdateOne() *queries.UpdateOneQuery
    UpdateMany() *queries.UpdateManyQuery
    DeleteOne() *queries.DeleteOneQuery
    DeleteMany() *queries.DeleteManyQuery
    BulkWrite() *queries.BulkWriteQuery
}
```

## Hooks System

MongoZ provides a powerful hooks system that allows you to execute custom logic before and after database operations. This is useful for logging, validation, caching, auditing, and other cross-cutting concerns.

### Hook Configuration

```go
import (
    "github.com/xanhz/mongoz/hooks"
)

// Create hook manager
hook := hooks.New()

// Configure repository with hooks
repo := mongoz.NewRepository[User](mongoz.Config{
    Client:         client,
    Hook:           hook,  // Add hook manager
    DBName:         "myapp",
    CollectionName: "users",
})
```

### Pre-Hooks

Pre-hooks are executed before the database operation. They can modify the context or return an error to prevent the operation:

```go
// Add logging pre-hook for all find operations
hook.Pre(hooks.EventFind, func(ctx context.Context, query any) (context.Context, error) {
    if findQuery, ok := query.(*queries.FindQuery[User]); ok {
        log.Printf("Executing find query with filter: %+v", findQuery.GetFilter())
    }
    return ctx, nil
})

// Add validation pre-hook for insert operations
hook.Pre(hooks.EventInsertOne, func(ctx context.Context, query any) (context.Context, error) {
    // Add custom validation logic
    if insertQuery, ok := query.(*queries.InsertOneQuery[User]); ok {
        // Validate the document before insertion
        if err := ValidateUser(insertQuery.GetDocument()); err != nil {
            return ctx, err
        }
    }
    return ctx, nil
})

// Add request tracking
hook.Pre(hooks.EventFind, func(ctx context.Context, query any) (context.Context, error) {
    requestID := generateRequestID()
    ctx = context.WithValue(ctx, "request_id", requestID)
    log.Printf("Starting request %s", requestID)
    return ctx, nil
})
```

### Post-Hooks

Post-hooks are executed after the database operation completes. They receive both the query and the result:

```go
// Add caching post-hook for find operations
hook.Post(hooks.EventFindOne, func(ctx context.Context, query any, result any) (context.Context, error) {
    if user, ok := result.(*User); ok && user != nil {
        // Cache the result
        cacheKey := fmt.Sprintf("user:%s", user.ID)
        go cache.Set(cacheKey, user, 5*time.Minute)
        log.Printf("Cached user %s", user.ID)
    }
    return ctx, nil
})
```

### Available Hook Events

MongoZ supports hooks for all database operations:

```go
const (
    hooks.EventAggregate        = "aggregate"
    hooks.EventBulkWrite        = "bulk_write"
    hooks.EventCount            = "count"
    hooks.EventFind             = "find"
    hooks.EventFindOne          = "find_one"
    hooks.EventFindOneAndUpdate = "find_one_and_update"
    hooks.EventFindOneAndDelete = "find_one_and_delete"
    hooks.EventDeleteOne        = "delete_one"
    hooks.EventDeleteMany       = "delete_many"
    hooks.EventUpdateOne        = "update_one"
    hooks.EventUpdateMany       = "update_many"
    hooks.EventInsertOne        = "insert_one"
    hooks.EventInsertMany       = "insert_many"
)
```

### Hook Best Practices

1. **Keep hooks lightweight**: Avoid heavy operations in hooks as they execute synchronously
2. **Use goroutines for async operations**: For logging, metrics, etc., use goroutines to avoid blocking
3. **Handle errors gracefully**: Pre-hook errors prevent the operation, so be careful
4. **Use context for passing data**: Pass data between pre and post hooks using context
5. **Consider hook order**: Hooks execute in registration order, so register them accordingly

## Filter Builder

The filter builder provides a fluent interface for creating MongoDB filter conditions:

### Basic Filtering

```go
// Simple equality
users, err := repo.Find().
    Where(bson.M{"status": "active"}).
    Exec(ctx)

// Using builder methods
users, err := repo.Find().
    Equals("status", "active").
    GreaterThan("age", 18).
    Exec(ctx)
```

### Comparison Operators

```go
// Greater than, less than
repo.Find().
    GreaterThan("age", 18).
    LessThanOrEqual("age", 65).
    Exec(ctx)

// Not equal
repo.Find().
    Not("status", "deleted").
    Exec(ctx)
```

### Array Operations

```go
// In/Not In
repo.Find().
    In("role", bson.A{"admin", "moderator"}).
    NotIn("department", bson.A{"temp", "intern"}).
    Exec(ctx)

// All elements match
repo.Find().
    All("tags", bson.A{"golang", "mongodb"}).
    Exec(ctx)
```

### Logical Operators

```go
// AND conditions
repo.Find().
    And(bson.A{
        bson.M{"age": bson.M{"$gte": 18}},
        bson.M{"status": "active"},
    }).
    Exec(ctx)

// OR conditions
repo.Find().
    Or(bson.A{
        bson.M{"role": "admin"},
        bson.M{"department": "engineering"},
    }).
    Exec(ctx)
```

### Field Existence and Regex

```go
// Field exists
repo.Find().
    Exists("email", true).
    Exec(ctx)

// Regex matching
repo.Find().
    Regex("name", bson.Regex{Pattern: "^John", Options: "i"}).
    Exec(ctx)
```

## Update Builder

The update builder provides methods for creating MongoDB update operations:

### Set Operations

```go
// Set single field
result, err := repo.UpdateOne().
    Equals("_id", userID).
    Set("name", "John Doe").
    Exec(ctx)

// Set multiple fields
result, err := repo.UpdateOne().
    Equals("_id", userID).
    SetFields(bson.M{
        "name": "John Doe",
        "email": "john@example.com",
        "updated_at": time.Now(),
    }).
    Exec(ctx)
```

### Increment and Math Operations

```go
// Increment/decrement
repo.UpdateOne().
    Equals("_id", userID).
    Inc("login_count", 1).
    Inc("failed_attempts", -1).
    Exec(ctx)

// Multiply
repo.UpdateOne().
    Equals("_id", userID).
    Mul("score", 1.5).
    Exec(ctx)

// Min/Max
repo.UpdateOne().
    Equals("_id", userID).
    Min("best_time", newTime).
    Max("high_score", newScore).
    Exec(ctx)
```

### Array Operations

```go
// Add to array
repo.UpdateOne().
    Equals("_id", userID).
    Push("tags", "golang").
    AddToSet("skills", "mongodb").  // Only add if not exists
    Exec(ctx)

// Remove from array
repo.UpdateOne().
    Equals("_id", userID).
    Pull("tags", "deprecated").
    PopFirst("queue").              // Remove first element
    PopLast("history").             // Remove last element
    Exec(ctx)
```

### Unset and Date Operations

```go
// Remove fields
repo.UpdateOne().
    Equals("_id", userID).
    Unset("temporary_field").
    UnsetFields("field1", "field2", "field3").
    Exec(ctx)

// Set current date
repo.UpdateOne().
    Equals("_id", userID).
    CurrentDate("last_login").
    CurrentDateFields("updated_at", "modified_at").
    Exec(ctx)
```

## Query Examples

### Find Operations

```go
// Find with pagination
users, err := repo.Find().
    Where(bson.M{"department": "engineering"}).
    Sort(bson.M{"created_at": -1}).
    Skip(20).
    Limit(10).
    Exec(ctx)

// Find one document
user, err := repo.FindOne().
    Equals("email", "john@example.com").
    Exec(ctx)

// Find with projection
users, err := repo.Find().
    Where(bson.M{"status": "active"}).
    Projection(bson.M{"password": 0}).
    Exec(ctx)
```

### Count Operations

```go
// Simple count
count, err := repo.Count().
    Equals("status", "active").
    Exec(ctx)

// Count with complex filters
count, err := repo.Count().
    GreaterThan("age", 18).
    In("department", bson.A{"engineering", "sales"}).
    Exists("email", true).
    Exec(ctx)

// Count with date range
count, err := repo.Count().
    Where(bson.M{
        "created_at": bson.M{
            "$gte": startDate,
            "$lte": endDate,
        },
    }).
    Exec(ctx)

// Count with options
count, err := repo.Count().
    Where(bson.M{"department": "engineering"}).
    Limit(1000).                    // Limit count to maximum of 1000
    Hint("department_index").       // Use specific index
    Comment("Monthly user count").  // Add comment for profiling
    Exec(ctx)

// Count with logical operators
count, err := repo.Count().
    Or(bson.A{
        bson.M{"role": "admin"},
        bson.M{"permissions": bson.M{"$in": bson.A{"write", "admin"}}},
    }).
    Exec(ctx)
```

### Insert Operations

```go
// Insert single document
result, err := repo.InsertOne().
    Document(User{
        Name:  "John Doe",
        Email: "john@example.com",
        Age:   30,
    }).
    Exec(ctx)

// Insert multiple documents
users := []User{
    {Name: "Alice", Email: "alice@example.com", Age: 25},
    {Name: "Bob", Email: "bob@example.com", Age: 35},
}
result, err := repo.InsertMany().
    SetDocuments(users).
    Exec(ctx)
```

### Update Operations

```go
// Update one document
result, err := repo.UpdateOne().
    Equals("_id", userID).
    Set("name", "New Name").
    Inc("version", 1).
    CurrentDate("updated_at").
    Exec(ctx)

// Update many documents
result, err := repo.UpdateMany().
    Where(bson.M{"department": "engineering"}).
    Set("bonus_eligible", true).
    Exec(ctx)

// Find and update
user, err := repo.FindOneAndUpdate().
    Equals("email", "john@example.com").
    Inc("login_count", 1).
    CurrentDate("last_login").
    ReturnDocument(options.After).
    Exec(ctx)
```

### Delete Operations

```go
// Delete one document
result, err := repo.DeleteOne().
    Equals("_id", userID).
    Exec(ctx)

// Delete many documents
result, err := repo.DeleteMany().
    Where(bson.M{"status": "inactive"}).
    LessThan("last_login", cutoffDate).
    Exec(ctx)

// Find and delete
deletedUser, err := repo.FindOneAndDelete().
    Equals("_id", userID).
    Exec(ctx)
```

### Bulk Write Operations

```go
// Bulk write with mixed operations
result, err := repo.BulkWrite().
    InsertOne(&mongo.InsertOneModel{
        Document: User{
            Name:  "John Doe",
            Email: "john@example.com",
            Age:   30,
        },
    }).
    UpdateOne(&mongo.UpdateOneModel{
        Filter: bson.M{"email": "jane@example.com"},
        Update: bson.M{
            "$set": bson.M{"last_login": time.Now()},
            "$inc": bson.M{"login_count": 1},
        },
    }).
    DeleteOne(&mongo.DeleteOneModel{
        Filter: bson.M{"status": "deleted"},
    }).
    Exec(ctx)

// Bulk operations with options
result, err := repo.BulkWrite().
    InsertOne(&mongo.InsertOneModel{
        Document: User{Name: "Alice", Email: "alice@example.com"},
    }).
    InsertOne(&mongo.InsertOneModel{
        Document: User{Name: "Bob", Email: "bob@example.com"},
    }).
    UpdateMany(&mongo.UpdateManyModel{
        Filter: bson.M{"department": "engineering"},
        Update: bson.M{"$set": bson.M{"bonus_eligible": true}},
    }).
    DeleteMany(&mongo.DeleteManyModel{
        Filter: bson.M{
            "last_login": bson.M{"$lt": time.Now().AddDate(0, -6, 0)},
            "status": "inactive",
        },
    }).
    Ordered(false).                    // Execute operations in parallel
    BypassDocumentValidation(true).    // Skip validation
    Comment("Monthly cleanup batch").
    Exec(ctx)

// Check bulk write results
if result.InsertedCount > 0 {
    fmt.Printf("Inserted %d documents\n", result.InsertedCount)
}
if result.ModifiedCount > 0 {
    fmt.Printf("Modified %d documents\n", result.ModifiedCount)
}
if result.DeletedCount > 0 {
    fmt.Printf("Deleted %d documents\n", result.DeletedCount)
}
if result.UpsertedCount > 0 {
    fmt.Printf("Upserted %d documents\n", result.UpsertedCount)
    for id, upsertedID := range result.UpsertedIDs {
        fmt.Printf("Upserted ID at index %d: %v\n", id, upsertedID)
    }
}
```

### Aggregation

```go
// Basic aggregation pipeline using builder methods
results, err := repo.Aggregate().
    Match(bson.M{"department": "engineering"}).
    Group(bson.M{
        "_id": "$level",
        "count": bson.M{"$sum": 1},
        "avg_salary": bson.M{"$avg": "$salary"},
    }).
    Sort(bson.D{{"avg_salary", -1}}).
    Exec(ctx)

// Complex aggregation with multiple stages
results, err := repo.Aggregate().
    Match(bson.M{"status": "active"}).
    Project(bson.M{
        "name": 1,
        "department": 1,
        "salary": 1,
        "level": 1,
    }).
    Group(bson.M{
        "_id": bson.M{
            "department": "$department",
            "level": "$level",
        },
        "total_employees": bson.M{"$sum": 1},
        "avg_salary": bson.M{"$avg": "$salary"},
        "max_salary": bson.M{"$max": "$salary"},
    }).
    Sort(bson.D{{"avg_salary", -1}}).
    Limit(10).
    Exec(ctx)

// Aggregation with lookup (join)
results, err := repo.Aggregate().
    Match(bson.M{"status": "active"}).
    Lookup(bson.M{
        "from": "departments",
        "localField": "department_id",
        "foreignField": "_id",
        "as": "department_info",
    }).
    Unwind("$department_info").
    Project(bson.M{
        "name": 1,
        "department_name": "$department_info.name",
        "salary": 1,
    }).
    Exec(ctx)

// Using cursor for large datasets
cursor, err := repo.Aggregate().
    Match(bson.M{"created_at": bson.M{"$gte": startDate}}).
    Group(bson.M{
        "_id": bson.M{
            "year": bson.M{"$year": "$created_at"},
            "month": bson.M{"$month": "$created_at"},
        },
        "count": bson.M{"$sum": 1},
    }).
    Sort(bson.D{{"_id.year", 1}, {"_id.month", 1}}).
    AllowDiskUse(true).
    Cursor(ctx)
if err != nil {
    return err
}
defer cursor.Close(ctx)

for cursor.Next(ctx) {
    var result bson.M
    if err := cursor.Decode(&result); err != nil {
        return err
    }
    // Process result
}
```

## Advanced Usage

### Transactions

```go
session, err := repo.StartSession()
if err != nil {
    return err
}
defer session.EndSession(ctx)

err = mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
    return session.WithTransaction(sc, func(sc mongo.SessionContext) (interface{}, error) {
        // Perform multiple operations within transaction
        _, err := repo.UpdateOne().
            Equals("_id", userID).
            Inc("balance", -amount).
            Exec(sc)
        if err != nil {
            return nil, err
        }

        _, err = repo.InsertOne().
            SetDocument(Transaction{UserID: userID, Amount: amount}).
            Exec(sc)
        return nil, err
    })
})
```

### Custom Contexts and Options

```go
// With timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// With options
users, err := repo.Find().
    Where(bson.M{"status": "active"}).
    Sort(bson.M{"name": 1}).
    Limit(100).
    Hint("name_index").
    Exec(ctx)
```

## Testing

Run the test suite:

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./builders -v
```
