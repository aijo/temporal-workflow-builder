package activities

import (
	"context"
	"fmt"
	"log"
)

type LogActivityInput struct {
	Message string `json:"message"`
}

type LogActivityResult struct {
	Processed string `json:"processed"`
}

func LogActivity(ctx context.Context, input LogActivityInput) (LogActivityResult, error) {
	log.Printf("LogActivity received message: %s", input.Message)

	processed := fmt.Sprintf("Processed: %s", input.Message)

	return LogActivityResult{
		Processed: processed,
	}, nil
}

