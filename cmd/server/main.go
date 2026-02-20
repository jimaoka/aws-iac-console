package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jimaoka/aws-rdb-iac-console/internal/config"
	ghClient "github.com/jimaoka/aws-rdb-iac-console/internal/github"
	"github.com/jimaoka/aws-rdb-iac-console/internal/handler"
	"github.com/jimaoka/aws-rdb-iac-console/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	gh := ghClient.NewClient(cfg.GitHubToken, cfg.GitHubOwner, cfg.GitHubRepo, cfg.GitHubBaseBranch)
	svc := service.NewClusterService(gh)
	clusterHandler := handler.NewClusterHandler(svc)

	r := gin.New()
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return param.Method + " " + param.Path + " " + fmt.Sprintf("%d", param.StatusCode) + "\n"
	}))
	r.Use(gin.Recovery())
	r.Use(cors.Default())

	api := r.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	clusterHandler.RegisterRoutes(api)

	log.Fatal(r.Run(":" + cfg.Port))
}
