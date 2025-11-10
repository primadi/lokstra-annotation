package main

import (
	"fmt"

	"github.com/primadi/lokstra-annotation/annotation"
)

func main() {
	// Register TargetFile annotations
	annotation.Register("Repository", annotation.TargetFile)
	annotation.Register("API", annotation.TargetFile)

	// Register TargetStruct annotations
	annotation.Register("Service", annotation.TargetStruct)
	annotation.Register("Entity", annotation.TargetStruct)
	annotation.Register("Contract", annotation.TargetStruct)

	// Register TargetField annotations
	annotation.Register("Inject", annotation.TargetField)
	annotation.Register("Required", annotation.TargetField)
	annotation.Register("Config", annotation.TargetField)
	annotation.Register("Column", annotation.TargetField)
	annotation.Register("Index", annotation.TargetField)
	annotation.Register("Validate", annotation.TargetField)

	// Register TargetFunc annotations
	annotation.Register("Handler", annotation.TargetFunc)
	annotation.Register("Middleware", annotation.TargetFunc)
	annotation.Register("Query", annotation.TargetFunc)

	// Register TargetMethod annotations
	annotation.Register("Cache", annotation.TargetMethod)
	annotation.Register("Transaction", annotation.TargetMethod)
	annotation.Register("Async", annotation.TargetMethod)
	annotation.Register("Operation", annotation.TargetMethod)

	// Register TargetInterface annotations
	annotation.Register("Provider", annotation.TargetInterface)
	annotation.Register("Contract", annotation.TargetInterface)

	result, err := annotation.ProcessFolder("./sample")
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Annotation Processing Results ===")
	fmt.Println()

	// Group annotations by type
	byType := make(map[annotation.TargetType][]annotation.Annotation)
	for _, a := range result.Updated {
		byType[a.TargetType] = append(byType[a.TargetType], a)
	}

	// Display by TargetType
	targetTypes := []annotation.TargetType{
		annotation.TargetFile,
		annotation.TargetStruct,
		annotation.TargetField,
		annotation.TargetFunc,
		annotation.TargetMethod,
		annotation.TargetInterface,
	}

	for _, tt := range targetTypes {
		anns := byType[tt]
		if len(anns) == 0 {
			continue
		}
		fmt.Printf("--- %s Annotations ---\n", tt.String())
		for _, a := range anns {
			fmt.Printf("  @%s", a.Name)
			if len(a.Args) > 0 {
				fmt.Printf("(")
				first := true
				for k, v := range a.Args {
					if !first {
						fmt.Printf(", ")
					}
					fmt.Printf("%s=%q", k, v)
					first = false
				}
				fmt.Printf(")")
			}
			if a.TargetName != "" {
				fmt.Printf(" -> %s", a.TargetName)
			}
			fmt.Printf(" [%s:%d]\n", a.File, a.Line)
		}
		fmt.Println()
	}

	// Display errors
	if len(result.Errors) > 0 {
		fmt.Printf("--- Validation Errors (%d) ---\n", len(result.Errors))
		for _, err := range result.Errors {
			fmt.Printf("  ❌ %s\n", err)
		}
		fmt.Println()
	}

	// Summary
	fmt.Printf("Summary: %d annotations processed", len(result.Updated))
	if len(result.Errors) > 0 {
		fmt.Printf(", %d errors", len(result.Errors))
	}
	fmt.Println()
}
