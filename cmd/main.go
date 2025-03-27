package main

import (
    "context"
    "log/slog"
    "os"
    "os/signal"
    "strconv"
    "syscall"
    "time"

    "github.com/joho/godotenv"
    _ "github.com/lib/pq"
    "github.com/spf13/viper"
    "github.com/zhashkevych/todo-app"
    "github.com/zhashkevych/todo-app/pkg/handler"
    "github.com/zhashkevych/todo-app/pkg/repository"
    "github.com/zhashkevych/todo-app/pkg/service"
)

// @title Todo App API
// @version 1.0
// @description API Server for TodoList Application

// @host localhost:8000
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    if err := initConfig(); err != nil {
        logger.Error("error initializing configs", "error", err)
        os.Exit(1)
    }

    if err := godotenv.Load(); err != nil {
        logger.Error("error loading env variables", "error", err)
        os.Exit(1)
    }

    db, err := repository.NewPostgresDB(repository.Config{
        Host:     viper.GetString("db.host"),
        Port:     viper.GetString("db.port"),
        Username: viper.GetString("db.username"),
        DBName:   viper.GetString("db.dbname"),
        SSLMode:  viper.GetString("db.sslmode"),
        Password: os.Getenv("DB_PASSWORD"),
    })
    if err != nil {
        logger.Error("failed to initialize db", "error", err)
        os.Exit(1)
    }

    repos := repository.NewRepository(db)

    // Auth configuration from env/config
    signingKey := os.Getenv("JWT_SIGNING_KEY")
    ttlHoursStr := os.Getenv("JWT_TTL_HOURS")
    var ttl time.Duration
    if ttlHoursStr != "" {
        if h, err := strconv.Atoi(ttlHoursStr); err == nil {
            ttl = time.Duration(h) * time.Hour
        }
    }
    services := service.NewService(repos, service.AuthConfig{SigningKey: signingKey, TokenTTL: ttl})
    handlers := handler.NewHandler(services)

    srv := new(todo.Server)
    go func() {
        if err := srv.Run(viper.GetString("port"), handlers.InitRoutes()); err != nil {
            logger.Error("error occurred while running http server", "error", err)
        }
    }()

    logger.Info("TodoApp started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

    logger.Info("TodoApp shutting down")

    // graceful shutdown with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        logger.Error("server shutdown error", "error", err)
    }

    if err := db.Close(); err != nil {
        logger.Error("db close error", "error", err)
    }
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}
