# Annotation Validation Examples

This document explains the validation feature added to the lokstra-annotation package.

## Overview

The annotation scanner now validates that annotations are used on the correct target types. When you register an annotation with a specific `TargetType`, the scanner will check that it's only used on that type of code element.

## How It Works

1. **Registration** - You register each annotation with its expected target type:
   ```go
   annotation.Register("Service", annotation.TargetStruct)
   ```

2. **Detection** - The scanner detects what type of element the annotation is actually on

3. **Validation** - If there's a mismatch, an error is generated

4. **Reporting** - Errors are included in `ProcessResult.Errors`

## Example Validation Errors

### ❌ Struct Annotation on Function

**Registration:**
```go
annotation.Register("Service", annotation.TargetStruct)
```

**Invalid Usage:**
```go
// @Service(name="wrong")
func WrongServicePlacement() {}
```

**Error Message:**
```
errors.go:5: annotation @Service expects struct but found func on 'WrongServicePlacement'
```

**Correct Usage:**
```go
// @Service(name="auth")
type AuthService struct{}
```

### ❌ Field Annotation on Method

**Registration:**
```go
annotation.Register("Validate", annotation.TargetField)
```

**Invalid Usage:**
```go
// @Validate(required="true")
func (s *Service) Process() {}
```

**Error Message:**
```
demo.go:22: annotation @Validate expects field but found method on 'Process'
```

**Correct Usage:**
```go
type User struct {
    // @Validate(required="true")
    Email string
}
```

### ❌ Function Annotation on Struct

**Registration:**
```go
annotation.Register("Handler", annotation.TargetFunc)
```

**Invalid Usage:**
```go
// @Handler(path="/test")
type WrongHandlerPlacement struct{}
```

**Error Message:**
```
errors.go:9: annotation @Handler expects func but found struct on 'WrongHandlerPlacement'
```

**Correct Usage:**
```go
// @Handler(path="/api/users")
func GetUsers() {}
```

### ❌ Interface Annotation on Struct

**Registration:**
```go
annotation.Register("Contract", annotation.TargetInterface)
```

**Invalid Usage:**
```go
// @Contract(name="storage")
type Storage struct{}
```

**Error Message:**
```
interfaces.go:4: annotation @Contract expects interface but found struct on 'Storage'
```

**Correct Usage:**
```go
// @Contract(name="storage")
type Storage interface {
    Save(key string) error
}
```

## Test File: errors.go

The `examples/simple_scan/sample/errors.go` file contains intentional validation errors for testing:

```go
package sample

// @Service(name="wrong")
// ERROR: Service should be on struct, not on func
func WrongServicePlacement() {}

// @Handler(path="/test")
// ERROR: Handler should be on func, not on struct
type WrongHandlerPlacement struct{}

// @Column(name="test")
// ERROR: Column should be on field, not on interface
type WrongColumnPlacement interface{}

type ErrorExample struct {
    // @Handler(path="/wrong")
    // ERROR: Handler should be on func, not on field
    WrongField string
}

// @Entity(table="wrong")
// ERROR: Entity should be on struct, not on method
func (e *ErrorExample) WrongMethod() {}
```

## Error Message Format

All validation errors follow this format:

```
{filename}:{line}: annotation @{name} expects {expected_type} but found {actual_type} on '{target_name}'
```

Components:
- **filename** - Just the filename (not full path)
- **line** - Line number where annotation appears
- **name** - Annotation name
- **expected_type** - The TargetType it was registered with
- **actual_type** - The TargetType that was detected
- **target_name** - Name of the code element

## Accessing Validation Errors

```go
result, err := annotation.ProcessFolder("./sample")
if err != nil {
    log.Fatal(err)
}

// Check for validation errors
if len(result.Errors) > 0 {
    fmt.Println("Validation Errors:")
    for _, validationErr := range result.Errors {
        fmt.Printf("  ❌ %s\n", validationErr.Message)
        
        // Access the problematic annotation
        ann := validationErr.Annotation
        fmt.Printf("     Annotation: @%s at %s:%d\n", 
            ann.Name, ann.File, ann.Line)
    }
}
```

## AnnotationError Structure

```go
type AnnotationError struct {
    Annotation Annotation  // The annotation that caused the error
    Message    string      // Human-readable error message
}
```

## Benefits

1. **Early Detection** - Catch annotation misuse during scanning
2. **Clear Messages** - Know exactly what's wrong and where
3. **Type Safety** - Ensure annotations are used correctly
4. **Better DX** - Immediate feedback for developers
5. **Automated Checking** - No need for manual verification

## Disabling Validation

If you want to allow an annotation on any target type, simply don't register it:

```go
// Not registered - will be detected but not validated
// Can be used on any target type
```

Or register it with `TargetUnknown` (if you add that capability).

## Summary

The validation feature ensures that annotations are used correctly according to their registered target types. This helps catch errors early and provides clear, actionable error messages to developers.
