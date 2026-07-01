package models

import "time"

type Calificacion struct {
	AlumnoID  string    `json:"alumno_id"`
	MateriaID string    `json:"materia_id"`
	Valor     float64   `json:"valor"`
	Fecha     time.Time `json:"fecha"`
}
