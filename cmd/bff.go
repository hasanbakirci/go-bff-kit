package cmd

import (
	"context"
	productHandler "go-bff-kit/internal/bff/handler/product"
	userHandler "go-bff-kit/internal/bff/handler/user"
	"go-bff-kit/internal/bff/routes"
	"go-bff-kit/internal/client"
	"go-bff-kit/internal/client/product_api"
	"go-bff-kit/internal/client/user_api"
	"go-bff-kit/internal/config"
	"go-bff-kit/internal/service/product"
	"go-bff-kit/internal/service/user"
	"go-bff-kit/pkg/log"
	"go-bff-kit/pkg/middleware"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var bffCmd = &cobra.Command{
	Use:   "bff",
	Short: "Start the BFF server",
	Run: func(cmd *cobra.Command, args []string) {
		env, _ := cmd.Flags().GetString("env")
		if env == "" {
			env = os.Getenv("APP_ENV")
		}
		if env == "" {
			env = "dev"
		}
		runBff(env)
	},
}

func init() {
	rootCmd.AddCommand(bffCmd)
	bffCmd.Flags().StringP("env", "e", "", "Application environment (dev, prod, etc.)")
}

// @title           Go BFF Kit API
// @version         1.0
// @description     BFF service for mobile and web clients.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1
func runBff(env string) {
	// Initialize Logger
	logrusLogger := log.SetupLogger()

	// Load Configuration
	cfg, err := config.Load(env)
	if err != nil {
		logrusLogger.WithFields(logrus.Fields{"error": err}).Fatal("Failed to load configuration")
	}

	productBase := client.NewBaseClient(cfg.Client, client.ProductAPIName)
	userBase := client.NewBaseClient(cfg.Client, client.UserAPIName)

	// ProductAPI client needs BaseURL.
	productClient := product_api.NewClient(productBase, cfg.Services.Product)
	userClient := user_api.NewClient(userBase, cfg.Services.User)

	// Initialize Services
	userService := user.NewService(userClient)
	productService := product.NewService(productClient, userService)

	// Initialize Handlers
	productHandler := productHandler.NewHandler(productService)
	userH := userHandler.NewHandler(userService)

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true
	e.Logger = log.NewEchoAdapter(logrusLogger)

	// Global Middleware
	e.Use(echoMiddleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.CustomLogger(logrusLogger)) // Renamed/Refactored middleware

	// Custom Error Handler
	e.HTTPErrorHandler = middleware.GlobalErrorHandler(logrusLogger) // Update error handler too

	// Routes
	// Health Check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "UP"})
	})

	// Register Routes
	handlers := &routes.Handlers{
		Product: productHandler,
		User:    userH,
	}
	routes.RegisterRoutes(e, handlers)

	// Start Server
	go func() {
		addr := ":" + cfg.App.Port
		logrusLogger.WithFields(logrus.Fields{"addr": addr}).Info("Starting server")
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, os.Kill)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logrusLogger.Info("Shutting down server...")
	if err := e.Shutdown(ctx); err != nil {
		logrusLogger.WithFields(logrus.Fields{"error": err.Error()}).Fatal("Server forced to shutdown")
	}
	logrusLogger.Info("Server exited properly")
}
