package main

import (
	"log"
	"net/http"

	"github.com/jimaoka/aws-rdb-iac-console/internal/config"
	ghClient "github.com/jimaoka/aws-rdb-iac-console/internal/github"
	"github.com/jimaoka/aws-rdb-iac-console/internal/handler"
	"github.com/jimaoka/aws-rdb-iac-console/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	gh := ghClient.NewClient(cfg.GitHubToken, cfg.GitHubOwner, cfg.GitHubRepo, cfg.GitHubBaseBranch)
	svc := service.NewClusterService(gh)
	clusterHandler := handler.NewClusterHandler(svc)

	e := echo.New()
	e.HTTPErrorHandler = handler.CustomHTTPErrorHandler
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:    true,
		LogStatus: true,
		LogMethod: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			log.Printf("%s %s %d", v.Method, v.URI, v.Status)
			return nil
		},
	}))
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	api := e.Group("/api/v1")
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	clusterHandler.RegisterRoutes(api)

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
