package annotation

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ProcessFolder(root string) (*ProcessResult, error) {
	var anns []Annotation
	var errors []AnnotationError

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		fileAnns, fileErrors := scanFile(path)
		anns = append(anns, fileAnns...)
		errors = append(errors, fileErrors...)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &ProcessResult{
		Updated:  anns,
		Errors:   errors,
		Checksum: "dev-placeholder",
	}, nil
}

func scanFile(path string) ([]Annotation, []AnnotationError) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	var anns []Annotation
	var errors []AnnotationError
	scanner := bufio.NewScanner(file)
	lineNum := 1
	var pendingAnnotations []Annotation
	var insideInterface bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Track if we're inside an interface
		if strings.HasPrefix(line, "type ") && strings.Contains(line, "interface") {
			insideInterface = true
		} else if insideInterface && line == "}" {
			insideInterface = false
		}

		// Parse annotations
		if strings.HasPrefix(line, "// @") {
			parsed := ParseLine(line)
			for _, a := range parsed {
				a.File = path
				a.Line = lineNum
				pendingAnnotations = append(pendingAnnotations, a)
			}
		} else if len(pendingAnnotations) > 0 {
			// Next line after annotation - determine target type
			targetType := detectTargetType(line, insideInterface)

			for _, ann := range pendingAnnotations {
				ann.TargetType = targetType
				ann.TargetName = extractTargetName(line, targetType)

				// Validate annotation
				if registeredType, exists := registered[ann.Name]; exists {
					if registeredType != targetType && targetType != TargetUnknown {
						errors = append(errors, AnnotationError{
							Annotation: ann,
							Message: fmt.Sprintf(
								"%s:%d: annotation @%s expects %s but found %s on '%s'",
								filepath.Base(path), ann.Line, ann.Name,
								registeredType.String(), targetType.String(), ann.TargetName,
							),
						})
					}
				}

				anns = append(anns, ann)
			}

			pendingAnnotations = nil
		}

		lineNum++
	}

	return anns, errors
}

func detectTargetType(line string, insideInterface bool) TargetType {
	trimmed := strings.TrimSpace(line)

	// Check for package declaration (TargetFile)
	if strings.HasPrefix(trimmed, "package ") {
		return TargetFile
	}

	// Check for type declaration
	if strings.HasPrefix(trimmed, "type ") {
		// Interface
		if strings.Contains(trimmed, "interface") {
			return TargetInterface
		}
		// Struct
		if strings.Contains(trimmed, "struct") {
			return TargetStruct
		}
		// Could be other type declaration, default to struct
		return TargetStruct
	}

	// Check for function
	if strings.HasPrefix(trimmed, "func ") {
		// Method (has receiver)
		if strings.Contains(trimmed, "(") && strings.Index(trimmed, "(") < strings.Index(trimmed, "func ") {
			return TargetMethod
		}
		// Check if it's a method by looking for receiver
		afterFunc := strings.TrimPrefix(trimmed, "func ")
		if strings.HasPrefix(afterFunc, "(") {
			return TargetMethod
		}
		return TargetFunc
	}

	// Check for field or interface method
	if len(trimmed) > 0 && !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "/*") {
		parts := strings.Fields(trimmed)
		if len(parts) >= 1 && isIdentifier(parts[0]) {
			// Inside interface - it's a method definition
			if insideInterface {
				return TargetMethod
			}
			// Could be a field
			if len(parts) >= 2 {
				return TargetField
			}
		}
	}

	return TargetUnknown
}

func extractTargetName(line string, targetType TargetType) string {
	trimmed := strings.TrimSpace(line)

	switch targetType {
	case TargetFile:
		// Extract package name
		if strings.HasPrefix(trimmed, "package ") {
			return strings.Fields(trimmed)[1]
		}

	case TargetStruct, TargetInterface:
		// Extract type name
		if strings.HasPrefix(trimmed, "type ") {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				return parts[1]
			}
		}

	case TargetFunc:
		// Extract function name
		if strings.HasPrefix(trimmed, "func ") {
			afterFunc := strings.TrimPrefix(trimmed, "func ")
			if idx := strings.Index(afterFunc, "("); idx > 0 {
				return strings.TrimSpace(afterFunc[:idx])
			}
		}

	case TargetMethod:
		// Extract method name (either from func receiver or interface method)
		if strings.HasPrefix(trimmed, "func ") {
			afterFunc := strings.TrimPrefix(trimmed, "func ")
			// Skip receiver
			if idx := strings.Index(afterFunc, ")"); idx > 0 {
				afterReceiver := strings.TrimSpace(afterFunc[idx+1:])
				if idx2 := strings.Index(afterReceiver, "("); idx2 > 0 {
					return strings.TrimSpace(afterReceiver[:idx2])
				}
			}
		} else {
			// Interface method - extract method name
			parts := strings.Fields(trimmed)
			if len(parts) >= 1 && isIdentifier(parts[0]) {
				name := parts[0]
				if idx := strings.Index(name, "("); idx > 0 {
					return name[:idx]
				}
				return name
			}
		}

	case TargetField:
		// Extract field name
		parts := strings.Fields(trimmed)
		if len(parts) >= 1 && isIdentifier(parts[0]) {
			return parts[0]
		}
	}

	return ""
}

func isIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}
	// Simple check: starts with letter or underscore
	first := rune(s[0])
	return (first >= 'A' && first <= 'Z') || (first >= 'a' && first <= 'z') || first == '_'
}
