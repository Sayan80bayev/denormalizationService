package main

import (
	"denormalizationService/internal/bootstrap"
	routes "denormalizationService/internal/router"
	"github.com/Sayan80bayev/go-project/pkg/logging"
	"github.com/gin-gonic/gin"
)

func main() {
	log := logging.GetLogger()

	c, err := bootstrap.Init()
	if err != nil {
		log.Warnf("Error initializing config: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(logging.Middleware)
	gin.DefaultWriter = log.Out
	routes.SetupRouter(r, c)

	err = r.Run(":" + c.Config.Port)
	if err != nil {
		panic(err)
	}
}
