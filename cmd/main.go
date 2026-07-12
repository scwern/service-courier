package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"service-courier/internal/metrics"
	"syscall"
	"time"

	"service-courier/internal/config"
	"service-courier/internal/consumer/kafka"
	"service-courier/internal/db"
	"service-courier/internal/handler"
	"service-courier/internal/repository"
	"service-courier/internal/server"
	"service-courier/internal/service"
	"service-courier/internal/worker/expireddelivery"

	"github.com/joho/godotenv"
)

func main() {
	log.SetOutput(os.Stdout)

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	metrics.Register()

	dbCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(dbCtx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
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
		return fmt.Errorf("create order consumer: %w", err)
	}
	defer func() {
		if err := orderConsumer.Close(); err != nil {
			log.Printf("close order consumer: %v", err)
		}
	}()

	apiRouter := server.NewRouter(courierHandler, deliveryHandler)
	metricsRouter := server.NewMetricsRouter()
	healthRouter := server.NewHealthRouter()
	pprofRouter := server.NewPprofRouter()

	apiServer := &http.Server{
		Addr:    ":" + cfg.HTTP.Port,
		Handler: apiRouter,
	}

	metricsServer := &http.Server{
		Addr:    ":" + cfg.Metrics.Port,
		Handler: metricsRouter,
	}

	healthServer := &http.Server{
		Addr:    ":" + cfg.Health.Port,
		Handler: healthRouter,
	}

	pprofServer := &http.Server{
		Addr:    net.JoinHostPort(cfg.Pprof.Host, cfg.Pprof.Port),
		Handler: pprofRouter,
	}

	startServer := func(name string, srv *http.Server) {
		go func() {
			log.Printf("%s server listening on %s", name, srv.Addr)

			if err := srv.ListenAndServe(); err != nil &&
				!errors.Is(err, http.ErrServerClosed) {
				log.Printf("%s server error: %v", name, err)
			}
		}()
	}

	startServer("api", apiServer)
	startServer("metrics", metricsServer)
	startServer("health", healthServer)
	startServer("pprof", pprofServer)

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

	servers := []*http.Server{
		apiServer,
		metricsServer,
		healthServer,
		pprofServer,
	}

	for _, srv := range servers {
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("server shutdown error addr=%s: %v", srv.Addr, err)
		}
	}

	return nil
}
