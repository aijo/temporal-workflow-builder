package workflows

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/sdk/workflow"

	"workflow-builder/backend/internal/activities"
)

type DemoWorkflowInput struct {
	Message string                 `json:"message"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

type NodeExecutionResult struct {
	NodeID          string `json:"nodeId"`
	Label           string `json:"label"`
	Kind            string `json:"kind"`
	Notes           string `json:"notes,omitempty"`
	HTTPStatusCode  int    `json:"httpStatusCode,omitempty"`
	HTTPBodyPreview string `json:"httpBodyPreview,omitempty"`
}

type DemoWorkflowResult struct {
	// WorkflowID is populated by the service layer after the workflow completes.
	// It helps the UI and external callers understand which Temporal workflow
	// instance produced this result.
	WorkflowID           string               `json:"workflowId,omitempty"`
	OriginalGraph        string               `json:"originalGraph"`
	PathNodeIDs          []string             `json:"pathNodeIds,omitempty"`
	NodeResults          []NodeExecutionResult `json:"nodeResults,omitempty"`
	FinalHTTPStatusCode  int                  `json:"finalHttpStatusCode,omitempty"`
	FinalHTTPBodyPreview string               `json:"finalHttpBodyPreview,omitempty"`
}

type graphHTTPConfig struct {
	Method string `json:"method"`
	URL    string `json:"url"`
}

type graphNodeData struct {
	Label      string           `json:"label"`
	Kind       string           `json:"kind"`
	HTTPConfig *graphHTTPConfig `json:"httpConfig"`
}

type graphNode struct {
	ID   string        `json:"id"`
	Type string        `json:"type"`
	Data graphNodeData `json:"data"`
}

type graphEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type graphPayload struct {
	Nodes []graphNode `json:"nodes"`
	Edges []graphEdge `json:"edges"`
}

// applyTemplate performs a very simple {{key}} substitution using values from
// params. It is intentionally minimal and just uses fmt.Sprint for rendering.
func applyTemplate(s string, params map[string]interface{}) string {
	if len(params) == 0 || !strings.Contains(s, "{{") {
		return s
	}
	out := s
	for k, v := range params {
		placeholder := "{{" + k + "}}"
		out = strings.ReplaceAll(out, placeholder, fmt.Sprint(v))
	}
	return out
}

func DemoWorkflow(ctx workflow.Context, input DemoWorkflowInput) (DemoWorkflowResult, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("DemoWorkflow started", "message", input.Message)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var payload graphPayload
	if err := json.Unmarshal([]byte(input.Message), &payload); err == nil && len(payload.Nodes) > 0 {
		logger.Info("Executing graph-based workflow", "nodeCount", len(payload.Nodes), "edgeCount", len(payload.Edges))
		return runGraphWorkflow(ctx, input.Message, payload, input.Params)
	}

	// Fallback: just log the raw message as a single step.
	logInput := activities.LogActivityInput{Message: input.Message}
	var logResult activities.LogActivityResult
	if err := workflow.ExecuteActivity(ctx, activities.LogActivity, logInput).Get(ctx, &logResult); err != nil {
		logger.Error("LogActivity fallback failed", "error", err)
		return DemoWorkflowResult{}, err
	}

	result := DemoWorkflowResult{
		OriginalGraph: input.Message,
		NodeResults: []NodeExecutionResult{
			{
				NodeID: "log",
				Label:  "LogActivity",
				Kind:   "process",
				Notes:  logResult.Processed,
			},
		},
	}

	logger.Info("DemoWorkflow completed (fallback)")
	return result, nil
}

func runGraphWorkflow(ctx workflow.Context, originalGraph string, payload graphPayload, params map[string]interface{}) (DemoWorkflowResult, error) {
	logger := workflow.GetLogger(ctx)
	runtimeParams := make(map[string]interface{}, len(params))
	for k, v := range params {
		runtimeParams[k] = v
	}


	nodesByID := make(map[string]graphNode)
	var inputIDs, outputIDs []string
	for _, n := range payload.Nodes {
		nodesByID[n.ID] = n

		kind := n.Data.Kind
		if kind == "" {
			if n.Type == "input" {
				kind = "input"
			} else if n.Type == "output" {
				kind = "output"
			} else {
				kind = "process"
			}
		}

		if kind == "input" {
			inputIDs = append(inputIDs, n.ID)
		}
		if kind == "output" {
			outputIDs = append(outputIDs, n.ID)
		}
	}

	if len(inputIDs) == 0 || len(outputIDs) == 0 {
		logger.Warn("graph missing input or output nodes", "inputs", len(inputIDs), "outputs", len(outputIDs))
		return DemoWorkflowResult{OriginalGraph: originalGraph}, nil
	}

	edgesFrom := make(map[string][]string)
	for _, e := range payload.Edges {
		edgesFrom[e.Source] = append(edgesFrom[e.Source], e.Target)
	}

	targets := make(map[string]bool)
	for _, id := range outputIDs {
		targets[id] = true
	}

	var (
		path    []string
		visited = make(map[string]bool)
	)

	var dfs func(string) bool
	dfs = func(cur string) bool {
		if visited[cur] {
			return false
		}
		visited[cur] = true
		path = append(path, cur)

		if targets[cur] {
			return true
		}

		for _, next := range edgesFrom[cur] {
			if dfs(next) {
				return true
			}
		}

		path = path[:len(path)-1]
		return false
	}

	foundPath := false
	for _, startID := range inputIDs {
		path = path[:0]
		for k := range visited {
			delete(visited, k)
		}
		if dfs(startID) {
			foundPath = true
			break
		}
	}

	if !foundPath {
		logger.Warn("no path from input to output found, returning graph only")
		return DemoWorkflowResult{OriginalGraph: originalGraph}, nil
	}

	logger.Info("executing path", "nodes", path)

	results := make([]NodeExecutionResult, 0, len(path))
	var finalStatus int
	var finalBodyPreview string

	for _, nodeID := range path {
		n := nodesByID[nodeID]
		kind := n.Data.Kind
		if kind == "" {
			if n.Type == "input" {
				kind = "input"
			} else if n.Type == "output" {
				kind = "output"
			} else {
				kind = "process"
			}
		}

		switch kind {
		case "input":
			msg := "Input node: " + n.Data.Label
			if len(runtimeParams) > 0 {
				if b, err := json.Marshal(runtimeParams); err == nil {
					msg += " | params=" + string(b)
				}
			}
			activityInput := activities.LogActivityInput{Message: msg}
			var activityResult activities.LogActivityResult
			if err := workflow.ExecuteActivity(ctx, activities.LogActivity, activityInput).Get(ctx, &activityResult); err != nil {
				logger.Error("LogActivity for input node failed", "nodeId", n.ID, "error", err)
				return DemoWorkflowResult{}, err
			}
			results = append(results, NodeExecutionResult{
				NodeID: n.ID,
				Label:  n.Data.Label,
				Kind:   kind,
				Notes:  activityResult.Processed,
			})

			// Track the last executed node in runtimeParams so that later
			// nodes can reference generic information about it if desired.
			runtimeParams["lastNodeId"] = n.ID
			runtimeParams["lastNodeLabel"] = n.Data.Label
			runtimeParams["lastNodeKind"] = kind

		case "http":
			cfg := n.Data.HTTPConfig
			if cfg == nil || cfg.URL == "" {
				results = append(results, NodeExecutionResult{
					NodeID: n.ID,
					Label:  n.Data.Label,
					Kind:   kind,
					Notes:  "no httpConfig or url set",
				})
				continue
			}

			method := cfg.Method
			if method == "" {
				method = "GET"
			}

			url := applyTemplate(cfg.URL, runtimeParams)

			// If this is a POST (or other write method), send the current
			// runtimeParams as a JSON body so callers can pass data from the
			// input node (and previous nodes) into the HTTP request.
			var body string
			headers := map[string]string{}
			if strings.EqualFold(method, "POST") || strings.EqualFold(method, "PUT") || strings.EqualFold(method, "PATCH") {
				if len(runtimeParams) > 0 {
					if b, err := json.Marshal(runtimeParams); err == nil {
						body = string(b)
						headers["Content-Type"] = "application/json"
					} else {
						logger.Error("failed to marshal runtimeParams for HTTP body", "nodeId", n.ID, "error", err)
					}
				}
			}

			req := activities.HTTPClientRequest{
				Method:  method,
				URL:     url,
				Headers: headers,
				Body:    body,
			}

			logger.Info("executing HTTPClientActivity for node", "nodeId", n.ID, "url", req.URL, "method", req.Method)

			var resp activities.HTTPClientResponse
			if err := workflow.ExecuteActivity(ctx, activities.HTTPClientActivity, req).Get(ctx, &resp); err != nil {
				logger.Error("HTTPClientActivity failed", "nodeId", n.ID, "error", err)
				return DemoWorkflowResult{}, err
			}

			preview := resp.Body
			if len(preview) > 256 {
				preview = preview[:256]
			}

			// Update rolling runtimeParams so subsequent nodes can reference
			// outputs from this HTTP node using templating (e.g. {{lastHttpBody}}).
			runtimeParams["lastHttpStatus"] = resp.StatusCode
			runtimeParams["lastHttpBody"] = resp.Body
			runtimeParams["lastNodeId"] = n.ID
			runtimeParams["lastNodeLabel"] = n.Data.Label
			runtimeParams["lastNodeKind"] = kind

			finalStatus = resp.StatusCode
			finalBodyPreview = preview

			results = append(results, NodeExecutionResult{
				NodeID:          n.ID,
				Label:           n.Data.Label,
				Kind:            kind,
				HTTPStatusCode:  resp.StatusCode,
				HTTPBodyPreview: preview,
			})

		case "output":
			note := "Reached output node"
			if finalStatus != 0 {
				note = "Output node received HTTP status " + strconv.Itoa(finalStatus)
			}
			activityInput := activities.LogActivityInput{Message: note}
			var activityResult activities.LogActivityResult
			if err := workflow.ExecuteActivity(ctx, activities.LogActivity, activityInput).Get(ctx, &activityResult); err != nil {
				logger.Error("LogActivity for output node failed", "nodeId", n.ID, "error", err)
				return DemoWorkflowResult{}, err
			}
			results = append(results, NodeExecutionResult{
				NodeID: n.ID,
				Label:  n.Data.Label,
				Kind:   kind,
				Notes:  activityResult.Processed,
			})

			// Update lastNode* metadata for generic chaining.
			runtimeParams["lastNodeId"] = n.ID
			runtimeParams["lastNodeLabel"] = n.Data.Label
			runtimeParams["lastNodeKind"] = kind

		default:
			msg := "Process node: " + n.Data.Label
			activityInput := activities.LogActivityInput{Message: msg}
			var activityResult activities.LogActivityResult
			if err := workflow.ExecuteActivity(ctx, activities.LogActivity, activityInput).Get(ctx, &activityResult); err != nil {
				logger.Error("LogActivity for process node failed", "nodeId", n.ID, "error", err)
				return DemoWorkflowResult{}, err
			}
			results = append(results, NodeExecutionResult{
				NodeID: n.ID,
				Label:  n.Data.Label,
				Kind:   kind,
				Notes:  activityResult.Processed,
			})

			// Update lastNode* metadata for generic chaining.
			runtimeParams["lastNodeId"] = n.ID
			runtimeParams["lastNodeLabel"] = n.Data.Label
			runtimeParams["lastNodeKind"] = kind
		}
	}

	res := DemoWorkflowResult{
		OriginalGraph:        originalGraph,
		PathNodeIDs:          path,
		NodeResults:          results,
		FinalHTTPStatusCode:  finalStatus,
		FinalHTTPBodyPreview: finalBodyPreview,
	}

	logger.Info("DemoWorkflow graph execution completed", "path", path)
	return res, nil
}

