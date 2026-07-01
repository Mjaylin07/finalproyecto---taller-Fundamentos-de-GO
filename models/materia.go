package models

type Materia struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Creditos int    `json:"creditos"`
	Profesor string `json:"profesor"`
}
