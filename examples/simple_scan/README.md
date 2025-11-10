# Simple Scan Example

This example demonstrates how to use the lokstra-annotation package to scan and process annotations in Go code.

## Overview

The annotation scanner supports all TargetType annotations:

1. **TargetFile** - Annotations on package declarations
2. **TargetStruct** - Annotations on struct types
3. **TargetField** - Annotations on struct fields
4. **TargetFunc** - Annotations on standalone functions
5. **TargetMethod** - Annotations on methods (with receivers) and interface methods
6. **TargetInterface** - Annotations on interface types

## Running the Example

```bash
cd examples/simple_scan
go run main.go
```

## Sample Files

### demo.go
Demonstrates:
- `@Service` on struct (TargetStruct)
- `@Inject`, `@Required`, `@Config` on fields (TargetField)
- `@Handler`, `@Middleware` on functions (TargetFunc)
- `@Cache`, `@Validate` on methods (TargetMethod)

### repository.go
Demonstrates:
- `@Repository` on package (TargetFile)
- `@Entity` on struct (TargetStruct)
- `@Column`, `@Index`, `@Validate` on fields (TargetField)
- `@Query` on function (TargetFunc)
- `@Transaction` on method (TargetMethod)

### interfaces.go
Demonstrates:
- `@API` on package (TargetFile)
- `@Contract`, `@Provider` on interfaces (TargetInterface)
- `@Operation`, `@Async` on interface methods (TargetMethod)

### errors.go
Demonstrates validation errors when annotations are placed on wrong targets.

## Usage Pattern

### 1. Register Annotations

```go
// Register each annotation with its expected target type
annotation.Register("Service", annotation.TargetStruct)
annotation.Register("Handler", annotation.TargetFunc)
annotation.Register("Cache", annotation.TargetMethod)
// ... etc
```

### 2. Process Folder

```go
result, err := annotation.ProcessFolder("./sample")
if err != nil {
    panic(err)
}
```

### 3. Access Results

```go
// Successfully parsed annotations
for _, ann := range result.Updated {
    fmt.Printf("@%s on %s at %s:%d\n", 
        ann.Name, ann.TargetName, ann.File, ann.Line)
}

// Validation errors (wrong target type)
for _, err := range result.Errors {
    fmt.Printf("Error: %s\n", err.Message)
}
```

## Annotation Format

Annotations follow the format:
```go
// @AnnotationName(key1="value1", key2="value2")
```

Example:
```go
// @Service(name="auth", type="shared")
type AuthService struct {
    // @Inject(type="database")
    DB string
}
```

## Validation

The scanner validates that annotations are placed on the correct target type:

✅ **Valid**: `@Service` on struct  
❌ **Invalid**: `@Service` on function → Error: "expects struct but found func"

See `errors.go` for examples of validation errors.

## Output

The example groups annotations by TargetType and shows:
- Annotation name and arguments
- Target name (struct/func/field/etc name)
- File location and line number
- Validation errors with clear messages

Example output:
```
--- struct Annotations ---
  @Service(name="auth", type="shared") -> AuthService [sample\demo.go:3]

--- Validation Errors (1) ---
  ❌ demo.go:22: annotation @Validate expects field but found method on 'Logout'
```
