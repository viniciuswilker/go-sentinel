package models

import "time"

type RegistroLog struct {
	Nivel    string    `json:"nivel" binding:"required"`
	Servico  string    `json:"servico" binding:"required"`
	Mensagem string    `json:"mensagem" binding:"required"`
	DataHora time.Time `json:"data_hora" `
}
