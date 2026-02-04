package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/viniciuswilker/go-sentinel/internal/models"
)

type ControladorLog struct {
	FilaLogs chan<- models.RegistroLog
}

func (ctrl *ControladorLog) Ingerir(c *gin.Context) {
	var entrada models.RegistroLog

	if err := c.ShouldBindJSON(&entrada); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido: " + err.Error()})
		return
	}

	if entrada.DataHora.IsZero() {
		entrada.DataHora = time.Now()
	}

	ctrl.FilaLogs <- entrada

	c.JSON(http.StatusAccepted, gin.H{"mensagem": "Log aceito e em processamento"})
}
