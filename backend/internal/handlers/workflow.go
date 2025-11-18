package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"workflow-builder/backend/internal/services"
	"workflow-builder/backend/internal/workflows"
)

type WorkflowHandler struct {
	temporal *services.TemporalService
}

func NewWorkflowHandler(temporal *services.TemporalService) *WorkflowHandler {
	return &WorkflowHandler{
		temporal: temporal,
	}
}

type DemoRequest struct {
	Message string                 `json:"message" binding:"required"`
	Params  map[string]interface{} `json:"params"`
}

func (h *WorkflowHandler) ExecuteDemoWorkflow(c *gin.Context) {
	var req DemoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := workflows.DemoWorkflowInput{
		Message: req.Message,
		Params:  req.Params,
	}

	result, err := h.temporal.StartDemoWorkflow(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to execute workflow",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": result,
	})
}
type WebhookDemoRequest struct {
	// Message is an optional serialized graph or payload.
	// If omitted, the workflow can still run using a default message.
	Message string                 `json:"message"`
	Params  map[string]interface{} `json:"params"`
}

// WebhookExecuteDemoWorkflow exposes a webhook-style endpoint that can be called
// by external systems (without the UI) to execute the demo workflow.
//
// This is intentionally similar to ExecuteDemoWorkflow but conceptually
// represents an "external trigger" for the same Temporal workflow.
func (h *WorkflowHandler) WebhookExecuteDemoWorkflow(c *gin.Context) {
	var req WebhookDemoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Fallback message if none is provided, so the workflow can still run.
	msg := req.Message
	if msg == "" {
		msg = "webhook trigger without explicit message"
	}

	input := workflows.DemoWorkflowInput{
		Message: msg,
		Params:  req.Params,
	}

	result, err := h.temporal.StartDemoWorkflow(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to execute workflow from webhook",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"triggeredBy": "webhook",
		"result":      result,
	})
}


