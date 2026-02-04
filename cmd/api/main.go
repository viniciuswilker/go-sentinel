package main

import (
	"github.com/gin-gonic/gin"
	"github.com/viniciuswilker/go-sentinel/internal/controllers"
	"github.com/viniciuswilker/go-sentinel/internal/worker"
)

func main() {
	motor := worker.NovoDespachante(1000)

	motor.Iniciar(5)

	ctrl := &controllers.ControladorLog{
		FilaLogs: motor.CanalLogs,
	}

	r := gin.Default()

	r.POST("/logs", ctrl.Ingerir)

	r.Run(":8081")
}
