package worker

import (
	"fmt"

	"github.com/viniciuswilker/go-sentinel/internal/models"
)

type Despachante struct {
	CanalLogs chan models.RegistroLog
}

func NovoDespachante(tamanhoFila int) *Despachante {
	return &Despachante{
		CanalLogs: make(chan models.RegistroLog, tamanhoFila),
	}
}

func (d *Despachante) Iniciar(quantidadeTrabalhadores int) {
	for i := 1; i <= quantidadeTrabalhadores; i++ {
		go d.trabalhador(i)
	}
}

func (d *Despachante) trabalhador(id int) {
	for log := range d.CanalLogs {
		fmt.Printf("[Trabalhador %d] Salvando Log: %s -> %s\n", id, log.Servico, log.Mensagem)
	}
}
