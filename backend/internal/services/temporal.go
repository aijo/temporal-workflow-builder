package services

import (
	"context"
	"fmt"
	"time"

	"go.temporal.io/sdk/client"
	temporalworker "go.temporal.io/sdk/worker"
	"go.uber.org/zap"

	"workflow-builder/backend/internal/activities"
	"workflow-builder/backend/internal/workflows"
)

const TaskQueue = "WORKFLOW_BUILDER_TASK_QUEUE"

type TemporalService struct {
	client client.Client
	logger *zap.Logger
}

func NewTemporalService(c client.Client, logger *zap.Logger) *TemporalService {
	return &TemporalService{
		client: c,
		logger: logger,
	}
}

func NewWorker(c client.Client, logger *zap.Logger) temporalworker.Worker {
	w := temporalworker.New(c, TaskQueue, temporalworker.Options{})
	w.RegisterWorkflow(workflows.DemoWorkflow)
	w.RegisterActivity(activities.LogActivity)
	w.RegisterActivity(activities.HTTPClientActivity)

	logger.Info("Temporal worker created")
	return w
}

func (s *TemporalService) StartDemoWorkflow(
	ctx context.Context,
	input workflows.DemoWorkflowInput,
) (*workflows.DemoWorkflowResult, error) {
	workflowID := fmt.Sprintf("demo-%d", time.Now().UnixNano())

	opts := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: TaskQueue,
	}

	s.logger.Info("starting demo workflow",
		zap.String("workflowID", workflowID),
		zap.String("taskQueue", TaskQueue),
	)

	we, err := s.client.ExecuteWorkflow(ctx, opts, workflows.DemoWorkflow, input)
	if err != nil {
		return nil, err
	}

	var result workflows.DemoWorkflowResult
	if err := we.Get(ctx, &result); err != nil {
		return nil, err
	}

	// Attach the Temporal workflow ID so the UI can display which instance
	// produced this result.
	result.WorkflowID = we.GetID()

	return &result, nil
}

