package models

import "time"

type Alumno struct {
	ID        string    `json:"id"`
	Nombre    string    `json:"nombre"`
	Apellido  string    `json:"apellido"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
