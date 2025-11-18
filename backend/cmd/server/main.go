package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.temporal.io/sdk/client"
	temporalworker "go.temporal.io/sdk/worker"
	"go.uber.org/zap"

	"workflow-builder/backend/internal/handlers"
	"workflow-builder/backend/internal/services"
)

const defaultHTTPAddr = ":8080"

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("cannot create logger: %v", err)
	}
	defer logger.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	temporalHostPort := os.Getenv("TEMPORAL_HOST_PORT")
	if temporalHostPort == "" {
		temporalHostPort = client.DefaultHostPort
	}

	temporalClient, err := client.Dial(client.Options{
		HostPort: temporalHostPort,
	})
	if err != nil {
		logger.Fatal("unable to create Temporal client", zap.Error(err))
	}
	defer temporalClient.Close()

	temporalService := services.NewTemporalService(temporalClient, logger)
	w := services.NewWorker(temporalClient, logger)

	go func() {
		logger.Info("starting Temporal worker", zap.String("taskQueue", services.TaskQueue))
		if err := w.Run(temporalworker.InterruptCh()); err != nil {
			logger.Fatal("unable to start worker", zap.Error(err))
		}
	}()

	router := gin.Default()

		// Basic CORS middleware to allow the frontend dev server to call this API
		router.Use(func(c *gin.Context) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Origin, Accept")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}

			c.Next()
		})

	workflowHandler := handlers.NewWorkflowHandler(temporalService)

	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/api/workflows/demo/execute", workflowHandler.ExecuteDemoWorkflow)
	// Webhook endpoint that can be called by external systems to execute the
	// demo workflow, independent of the React UI.
	// Example:
	//   curl -X POST http://localhost:8080/api/webhooks/demo/execute \
	//     -H "Content-Type: application/json" \
	//     -d '{"message":"...serialized graph json..."}'
	router.POST("/api/webhooks/demo/execute", workflowHandler.WebhookExecuteDemoWorkflow)


	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = defaultHTTPAddr
	}

	srv := &http.Server{
		Addr:    httpAddr,
		Handler: router,
	}

	go func() {
		logger.Info("starting HTTP server", zap.String("addr", httpAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server failed", zap.Error(err))
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	logger.Info("server stopped gracefully")
}

