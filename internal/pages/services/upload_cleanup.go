package services

import (
	"context"
	"log"

	"humadify/internal/utils"
)

// removeUploads deletes files whose database record was never stored.
func removeUploads(ctx context.Context, objectNames ...string) {
	for _, name := range objectNames {
		if name == "" {
			continue
		}
		if err := utils.DeleteFileFromMinio(context.WithoutCancel(ctx), name); err != nil {
			log.Printf("[WARN] remove orphaned upload %s: %v", name, err)
		}
	}
}
