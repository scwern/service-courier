package main

import (
	"context"
	"errors"
	"flag"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"os/signal"
	"service-courier/internal/config"
	"service-courier/internal/consumer/kafka"
	"service-courier/internal/db"
	"service-courier/internal/handler"
	"service-courier/internal/repository"
	"service-courier/internal/server"
	"service-courier/internal/service"
	"service-courier/internal/worker/expireddelivery"
	"syscall"
	"time"
)

func main() {
	log.SetOutput(os.Stdout)
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	dbCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(dbCtx, cfg.Postgres)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	portFlag := flag.String("port", "", "server port")
	flag.Parse()

	if *portFlag != "" {
		cfg.HTTP.Port = *portFlag
	}

	courierRepo := repository.NewCourierRepository(pool)
	courierService := service.NewCourierService(courierRepo)
	courierHandler := handler.NewCourierHandler(courierService)

	deliveryRepo := repository.NewDeliveryRepository(pool)
	deliveryTimeFactory := service.NewDeliveryTimeFactory()
	deliveryService := service.NewDeliveryService(deliveryRepo, deliveryTimeFactory)
	deliveryHandler := handler.NewDeliveryHandler(deliveryService)

	orderEventService := service.NewOrderEventService(deliveryService)

	orderConsumer, err := kafka.NewOrderConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.Topic,
		cfg.Kafka.DLQTopic,
		cfg.Kafka.GroupID,
		orderEventService,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer orderConsumer.Close()

	router := server.NewRouter(courierHandler, deliveryHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTP.Port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	appCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	const expiredDeliveryCheckInterval = 10 * time.Second
	expiredDeliveryWorker := expireddelivery.New(deliveryService, expiredDeliveryCheckInterval)

	go expiredDeliveryWorker.Run(appCtx)

	// REST polling from the previous task is no longer relevant.
	// Left here as a reminder:
	// orderGateway := order.NewGateway(cfg.OrderService.URL)
	// orderSyncService := service.NewOrderSyncService(
	// 	orderGateway,
	// 	deliveryService,
	// 	time.Now().Add(-cfg.OrderService.PollInterval),
	// )
	// orderPoller := orderpoller.New(orderSyncService, cfg.OrderService.PollInterval)
	// go orderPoller.Run(appCtx)
	go orderConsumer.Run(appCtx)
	<-appCtx.Done()

	log.Println("Shutting down service-courier")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal(err)
	}
}
