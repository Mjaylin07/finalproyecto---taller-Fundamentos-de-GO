package service

import (
	"encoding/json"
	"errors"
	"finalproyecto/models"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

type EscolarService struct {
	Alumnos        map[string]models.Alumno
	Materias       map[string]models.Materia
	Calificaciones []models.Calificacion
}

func NewEscolarService() *EscolarService {
	return &EscolarService{
		Alumnos:        make(map[string]models.Alumno),
		Materias:       make(map[string]models.Materia),
		Calificaciones: make([]models.Calificacion, 0),
	}
}

func (s *EscolarService) RegistrarAlumno(id, nombre, apellido, email string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("el ID del alumno no puede estar vacío")
	}
	if _, existe := s.Alumnos[id]; existe {
		return fmt.Errorf("el alumno con ID %s ya existe", id)
	}

	re := regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
	if !re.MatchString(strings.ToLower(email)) {
		return errors.New("el formato del email es inválido")
	}

	for _, a := range s.Alumnos {
		if strings.ToLower(a.Email) == strings.ToLower(email) {
			return errors.New("este email ya se encuentra registrado")
		}
	}

	s.Alumnos[id] = models.Alumno{
		ID:        id,
		Nombre:    nombre,
		Apellido:  apellido,
		Email:     email,
		CreatedAt: time.Now(),
	}
	return nil
}

func (s *EscolarService) RegistrarMateria(id, nombre string, creditos int, profesor string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("el ID de la materia no puede estar vacío")
	}
	if _, existe := s.Materias[id]; existe {
		return fmt.Errorf("la materia con ID %s ya existe", id)
	}
	if creditos <= 0 {
		return errors.New("los créditos deben ser un entero positivo mayor a 0")
	}

	for _, m := range s.Materias {
		if strings.ToLower(m.Nombre) == strings.ToLower(nombre) {
			return fmt.Errorf("la materia '%s' ya está registrada", nombre)
		}
	}

	s.Materias[id] = models.Materia{
		ID:       id,
		Nombre:   nombre,
		Creditos: creditos,
		Profesor: profesor,
	}
	return nil
}

func (s *EscolarService) RegistrarCalificacion(alumnoID, materiaID string, valor float64) error {
	if _, existe := s.Alumnos[alumnoID]; !existe {
		return fmt.Errorf("error: el alumno con ID %s no existe", alumnoID)
	}
	if _, existe := s.Materias[materiaID]; !existe {
		return fmt.Errorf("error: la materia con ID %s no existe", materiaID)
	}
	if valor < 0 || valor > 10 {
		return errors.New("la calificación debe estar entre 0 y 10")
	}

	for i, c := range s.Calificaciones {
		if c.AlumnoID == alumnoID && c.MateriaID == materiaID {
			s.Calificaciones[i].Valor = valor
			s.Calificaciones[i].Fecha = time.Now()
			return nil
		}
	}

	s.Calificaciones = append(s.Calificaciones, models.Calificacion{
		AlumnoID:  alumnoID,
		MateriaID: materiaID,
		Valor:     valor,
		Fecha:     time.Now(),
	})
	return nil
}

func (s *EscolarService) calcularPromedioAlumno(alumnoID string) (float64, int) {
	sum := 0.0
	count := 0
	for _, c := range s.Calificaciones {
		if c.AlumnoID == alumnoID {
			sum += c.Valor
			count++
		}
	}
	if count == 0 {
		return 0.0, 0
	}
	return sum / float64(count), count
}

func (s *EscolarService) GenerarBoleta(alumnoID string) {
	alumno, existe := s.Alumnos[alumnoID]
	if !existe {
		fmt.Println(" El alumno no existe.")
		return
	}

	fmt.Printf("\n  BOLETA DE CALIFICACIONES \n")
	fmt.Printf("Alumno: %s %s (ID: %s)\n", alumno.Nombre, alumno.Apellido, alumno.ID)
	fmt.Println("-------------------------------------")

	for _, c := range s.Calificaciones {
		if c.AlumnoID == alumnoID {
			materia := s.Materias[c.MateriaID]
			fmt.Printf("- %s: %.2f (Fecha: %s)\n", materia.Nombre, c.Valor, c.Fecha.Format("2006-01-02"))
		}
	}
	promedio, _ := s.calcularPromedioAlumno(alumnoID)
	fmt.Println("-------------------------------------")
	fmt.Printf("PROMEDIO GENERAL: %.2f\n=====================================\n", promedio)
}

func (s *EscolarService) ListarAlumnos(promedioMinimo float64) {
	fmt.Printf("\n  LISTADO DE ALUMNOS (Promedio Mínimo: %.1f) ====\n", promedioMinimo)
	encontrados := false

	for _, a := range s.Alumnos {
		prom, materiasCursadas := s.calcularPromedioAlumno(a.ID)
		if prom >= promedioMinimo || (materiasCursadas == 0 && promedioMinimo == 0) {
			fmt.Printf("ID: %s | %s %s | Email: %s | Promedio: %.2f\n", a.ID, a.Nombre, a.Apellido, a.Email, prom)
			encontrados = true
		}
	}
	if !encontrados {
		fmt.Println("No se encontraron alumnos que cumplan el criterio.")
	}
}

func (s *EscolarService) ReportePorMateria(materiaID string) {
	materia, existe := s.Materias[materiaID]
	if !existe {
		fmt.Println(" La materia no existe.")
		return
	}

	totalInscritos := 0
	maxCal := -1.0
	minCal := 11.0
	sumCal := 0.0

	fmt.Printf("\n  REPORTE DE MATERIA: %s ====\n", materia.Nombre)
	fmt.Printf("Profesor: %s | Créditos: %d\n", materia.Profesor, materia.Creditos)
	fmt.Println("Alumnos Inscritos:")

	for _, c := range s.Calificaciones {
		if c.MateriaID == materiaID {
			alumno := s.Alumnos[c.AlumnoID]
			fmt.Printf("- %s %s: %.2f\n", alumno.Nombre, alumno.Apellido, c.Valor)

			totalInscritos++
			sumCal += c.Valor
			if c.Valor > maxCal {
				maxCal = c.Valor
			}
			if c.Valor < minCal {
				minCal = c.Valor
			}
		}
	}

	if totalInscritos == 0 {
		fmt.Println("   No hay alumnos registrados con calificaciones en esta materia todavía.")
		return
	}

	fmt.Println("-------------------------------------")
	fmt.Printf("Total Inscritos: %d\n", totalInscritos)
	fmt.Printf("Calificación Más Alta: %.2f\n", maxCal)
	fmt.Printf("Calificación Más Baja: %.2f\n", minCal)
	fmt.Printf("Promedio de la Materia: %.2f\n=====================================\n", sumCal/float64(totalInscritos))
}

func (s *EscolarService) ReporteGeneral() {
	totalAlumnos := len(s.Alumnos)
	totalMaterias := len(s.Materias)
	sumGlobal := 0.0
	totalCalificaciones := len(s.Calificaciones)

	for _, c := range s.Calificaciones {
		sumGlobal += c.Valor
	}

	promedioGlobal := 0.0
	if totalCalificaciones > 0 {
		promedioGlobal = sumGlobal / float64(totalCalificaciones)
	}

	fmt.Println("\n=====================================")
	fmt.Println(" REPORTE GENERAL DEL SISTEMA")
	fmt.Println("=====================================")
	fmt.Printf("Total de Alumnos Registrados: %d\n", totalAlumnos)
	fmt.Printf("Total de Materias Registradas: %d\n", totalMaterias)
	fmt.Printf("Promedio Global del Sistema:   %.2f\n", promedioGlobal)
	fmt.Println("=====================================")
}

const (
	folderPath   = "data"
	studentsFile = "data/students.json"
	subjectsFile = "data/subjects.json"
	gradesFile   = "data/grades.json"
)

func (s *EscolarService) GuardarDatos() error {
	if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
		return fmt.Errorf("no se pudo crear el directorio data: %v", err)
	}

	studentsJSON, err := json.MarshalIndent(s.Alumnos, "", "  ")
	if err != nil {
		return fmt.Errorf("error al procesar JSON de alumnos: %v", err)
	}
	if err := os.WriteFile(studentsFile, studentsJSON, 0644); err != nil {
		return fmt.Errorf("error al escribir students.json: %v", err)
	}

	subjectsJSON, err := json.MarshalIndent(s.Materias, "", "  ")
	if err != nil {
		return fmt.Errorf("error al procesar JSON de materias: %v", err)
	}
	if err := os.WriteFile(subjectsFile, subjectsJSON, 0644); err != nil {
		return fmt.Errorf("error al escribir subjects.json: %v", err)
	}

	gradesJSON, err := json.MarshalIndent(s.Calificaciones, "", "  ")
	if err != nil {
		return fmt.Errorf("error al procesar JSON de calificaciones: %v", err)
	}
	if err := os.WriteFile(gradesFile, gradesJSON, 0644); err != nil {
		return fmt.Errorf("error al escribir grades.json: %v", err)
	}

	return nil
}

func (s *EscolarService) CargarDatos() {
	if data, err := os.ReadFile(studentsFile); err == nil {
		_ = json.Unmarshal(data, &s.Alumnos)
	}
	if data, err := os.ReadFile(subjectsFile); err == nil {
		_ = json.Unmarshal(data, &s.Materias)
	}
	if data, err := os.ReadFile(gradesFile); err == nil {
		_ = json.Unmarshal(data, &s.Calificaciones)
	}
}
