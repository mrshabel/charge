package main

import (
	"charge/internal/config"
	"charge/internal/db"
	"charge/internal/handler"
	"charge/internal/service"
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// get config
	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	// db
	db, err := db.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// services
	userService := service.NewUserService(db)
	paymentService := service.NewPaymentService(db)
	sessionService := service.NewSessionService(db)
	paystackService := service.NewPaystackService(cfg)
	whatsAppService := service.NewWhatsAppService(cfg)

	// handlers
	// userHandler := handler.NewUserHandler(userService)
	paymentHandler := handler.NewPaymentHandler(paymentService, paystackService, sessionService, userService, whatsAppService)
	whatsAppHandler := handler.NewWhatsAppHandler(paymentService, paystackService, sessionService, userService, whatsAppService)

	// server router
	r := gin.Default()
	webhooks := r.Group("/webhooks")
	{
		webhooks.POST("/paystack", paymentHandler.ProcessPaystackWebhook)
		webhooks.POST("/whatsapp", whatsAppHandler.ProcessWhatsAppWebhook)
	}
	// TODO: add admin rest endpoints

	server := &http.Server{
		Addr:         fmt.Sprintf(":%v", cfg.Port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	// run graceful shutdown in a separate goroutine
	done := make(chan struct{}, 1)
	go gracefulShutdown(server, done)

	log.Printf("Server starting on %s\n", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server error: %s", err)
	}

	// wait for the graceful shutdown to complete
	<-done
	log.Println("Graceful shutdown complete")
}

func gracefulShutdown(apiServer *http.Server, done chan struct{}) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")
	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := apiServer.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v\n", err)
	}

	log.Println("Server exiting")
	// notify the main goroutine that the shutdown is complete
	done <- struct{}{}
}
