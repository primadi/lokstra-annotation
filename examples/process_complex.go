package main

import (
	"fmt"
	"log"

	"github.com/primadi/lokstra-annotation/annotation"
)

func main() {
	fmt.Println("Processing complex annotations...")

	// Process with max 4 workers
	err := annotation.ProcessComplexAnnotations(
		"complex_scan/sample",
		4,
		func(ctx *annotation.RouterServiceContext) error {
			// Log processing
			log.Printf("Processing folder: %s", ctx.FolderPath)
			log.Printf("  - Skipped: %d files", len(ctx.SkippedFiles))
			log.Printf("  - Updated: %d files", len(ctx.UpdatedFiles))
			log.Printf("  - Deleted: %d files", len(ctx.DeletedFiles))

			// Generate code
			if err := annotation.GenerateCodeForFolder(ctx); err != nil {
				return err
			}

			return nil
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Processing complete!")
}
