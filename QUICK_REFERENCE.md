# Lokstra Annotation - Quick Reference

## Annotation TargetTypes

| TargetType | Description | Example |
|------------|-------------|---------|
| `TargetFile` | Package declarations | `// @Repository(name="users")` before `package` |
| `TargetStruct` | Struct type definitions | `// @Service(name="auth")` before `type AuthService struct` |
| `TargetField` | Struct fields | `// @Inject(type="db")` before field in struct |
| `TargetFunc` | Standalone functions | `// @Handler(path="/api")` before `func Handler()` |
| `TargetMethod` | Methods & Interface methods | `// @Cache(ttl="300")` before method or interface method |
| `TargetInterface` | Interface type definitions | `// @Provider(name="cache")` before `type Cache interface` |

## Usage

### 1. Register Annotations

```go
import "github.com/primadi/lokstra-annotation/annotation"

// Register annotations with their expected target types
annotation.Register("Service", annotation.TargetStruct)
annotation.Register("Handler", annotation.TargetFunc)
annotation.Register("Cache", annotation.TargetMethod)
annotation.Register("Inject", annotation.TargetField)
annotation.Register("API", annotation.TargetFile)
annotation.Register("Provider", annotation.TargetInterface)
```

### 2. Scan Code

```go
result, err := annotation.ProcessFolder("./path/to/code")
if err != nil {
    log.Fatal(err)
}
```

### 3. Process Results

```go
// Successfully parsed annotations
for _, ann := range result.Updated {
    fmt.Printf("Found @%s on %s (%s) at %s:%d\n",
        ann.Name,           // Annotation name (e.g., "Service")
        ann.TargetName,     // Target element name (e.g., "AuthService")
        ann.TargetType,     // Target type (e.g., TargetStruct)
        ann.File,           // Source file path
        ann.Line,           // Line number
    )
    
    // Access annotation arguments
    for key, value := range ann.Args {
        fmt.Printf("  %s = %v\n", key, value)
    }
}

// Validation errors
for _, err := range result.Errors {
    fmt.Printf("Error: %s\n", err.Message)
}
```

## Annotation Syntax

### Basic Annotation
```go
// @AnnotationName
```

### With Arguments
```go
// @AnnotationName(key1="value1", key2="value2")
```

### Multiple Annotations
```go
// @Annotation1(arg="value")
// @Annotation2(arg="value")
type MyStruct struct {}
```

## Examples by Target Type

### TargetFile
```go
// @Repository(name="users", connection="postgres")
package mypackage
```

### TargetStruct
```go
// @Service(name="auth", singleton="true")
type AuthService struct {
    // ...
}
```

### TargetField
```go
type MyStruct struct {
    // @Inject(type="database")
    // @Required
    DB *sql.DB
    
    // @Config(key="app.timeout", default="30")
    Timeout int
}
```

### TargetFunc
```go
// @Handler(path="/api/users", method="GET")
// @Middleware(name="auth")
func GetUsers() {
    // ...
}
```

### TargetMethod
```go
// @Cache(ttl="300", key="user:{id}")
func (s *Service) GetUser(id int) (*User, error) {
    // ...
}

// Also works on interface methods
type Storage interface {
    // @Async
    Save(data []byte) error
}
```

### TargetInterface
```go
// @Provider(name="cache_service")
// @Contract(version="v1")
type CacheProvider interface {
    Get(key string) (interface{}, error)
    Set(key string, value interface{}) error
}
```

## Validation

When an annotation is registered with a specific TargetType, the scanner validates that it's used correctly:

```go
annotation.Register("Service", annotation.TargetStruct)

// ✅ Valid usage
// @Service(name="auth")
type AuthService struct {}

// ❌ Invalid - will generate error
// @Service(name="auth")
func AuthHandler() {}
// Error: annotation @Service expects struct but found func on 'AuthHandler'
```

## Result Structure

```go
type Annotation struct {
    Name       string            // Annotation name
    Args       map[string]any    // Key-value arguments
    TargetType TargetType        // Where annotation was found
    TargetName string            // Name of target element
    File       string            // Source file path
    Line       int               // Line number
}

type ProcessResult struct {
    Added    []Annotation        // New annotations
    Updated  []Annotation        // Updated annotations
    Deleted  []string           // Deleted annotations
    Skipped  int                // Skipped count
    Errors   []AnnotationError  // Validation errors
    Checksum string             // Result checksum
}

type AnnotationError struct {
    Annotation Annotation        // The problematic annotation
    Message    string            // Error description
}
```

## Best Practices

1. **Register before scanning**: Always register annotations before calling `ProcessFolder`
2. **Check errors**: Always check both `err` and `result.Errors`
3. **Specific target types**: Use the most specific target type for your annotations
4. **Clear naming**: Use descriptive annotation names
5. **Document args**: Document expected arguments for your annotations
6. **Validation**: Leverage automatic validation to catch misuse early

## Complete Example

See `examples/simple_scan/` for a complete working example demonstrating all features.
