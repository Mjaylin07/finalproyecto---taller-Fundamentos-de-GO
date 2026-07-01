package main

import (
	"finalproyecto/service"
	"fmt"
)

func main() {
	sys := service.NewEscolarService()

	// 🔄 Cargar datos guardados previamente del disco
	sys.CargarDatos()

	// Si los mapas están vacíos en la primera ejecución, podemos poblar datos iniciales
	if len(sys.Alumnos) == 0 && len(sys.Materias) == 0 {
		fmt.Println(" Primera ejecución detectada. Inicializando datos de prueba...")
		_ = sys.RegistrarAlumno("100", "África", "Mujica", "africa@uaq.mx")
		_ = sys.RegistrarAlumno("101", "Edy", "Osmar", "edy.osmar@uaq.mx")
		_ = sys.RegistrarMateria("IF01", "Programación en Go", 8, "Dr. Corona")
		_ = sys.RegistrarMateria("IF02", "Bases de Datos", 6, "Prof. Martín")
		_ = sys.RegistrarCalificacion("100", "IF01", 9.5)
		_ = sys.RegistrarCalificacion("100", "IF02", 10.0)
		_ = sys.RegistrarCalificacion("101", "IF01", 8.8)

		// Guardar este estado inicial de inmediato
		_ = sys.GuardarDatos()
	}

	var opcion int
	for {
		fmt.Println("\n SISTEMA DE CONTROL ESCOLAR (Con Persistencia JSON)")
		fmt.Println("1. Registrar Alumno")
		fmt.Println("2. Registrar Materia")
		fmt.Println("3. Asignar/Actualizar Calificación")
		fmt.Println("4. Ver Boleta de Alumno")
		fmt.Println("5. Listar Alumnos (con filtro de promedio)")
		fmt.Println("6. Reporte por Materia")
		fmt.Println("7. Reporte General del Sistema")
		fmt.Println("8. Salir y Guardar Todo")
		fmt.Print("Seleccione una opción: ")
		fmt.Scanln(&opcion)

		if opcion == 8 {
			fmt.Print(" Guardando base de datos en archivos JSON... ")
			err := sys.GuardarDatos()
			if err != nil {
				fmt.Println("\n Error al guardar datos:", err)
			} else {
				fmt.Println("¡Éxito! Base de datos sincronizada.")
			}
			fmt.Println("¡Cerrando sistema escolar v1.1! Hasta luego.")
			break
		}

		switch opcion {
		case 1:
			var id, nom, ape, email string
			fmt.Print("ID del Alumno: ")
			fmt.Scanln(&id)
			fmt.Print("Nombre: ")
			fmt.Scanln(&nom)
			fmt.Print("Apellido: ")
			fmt.Scanln(&ape)
			fmt.Print("Email: ")
			fmt.Scanln(&email)

			err := sys.RegistrarAlumno(id, nom, ape, email)
			if err != nil {
				fmt.Println(" Error:", err)
			} else {
				fmt.Println(" Alumno registrado. Guardando en disco...")
				_ = sys.GuardarDatos()
			}

		case 2:
			var id, nombre, prof string
			var creds int
			fmt.Print("ID de la Materia: ")
			fmt.Scanln(&id)
			fmt.Print("Nombre de Materia: ")
			fmt.Scanln(&nombre)
			fmt.Print("Créditos: ")
			fmt.Scanln(&creds)
			fmt.Print("Profesor Asignado: ")
			fmt.Scanln(&prof)

			err := sys.RegistrarMateria(id, nombre, creds, prof)
			if err != nil {
				fmt.Println(" Error:", err)
			} else {
				fmt.Println(" Materia registrada. Guardando en disco...")
				_ = sys.GuardarDatos()
			}

		case 3:
			var alID, matID string
			var nota float64
			fmt.Print("ID del Alumno: ")
			fmt.Scanln(&alID)
			fmt.Print("ID de la Materia: ")
			fmt.Scanln(&matID)
			fmt.Print("Calificación (0.0 - 10.0): ")
			fmt.Scanln(&nota)

			err := sys.RegistrarCalificacion(alID, matID, nota)
			if err != nil {
				fmt.Println("ERROR ", err)
			} else {
				fmt.Println(" Calificación asentada. Guardando en disco...")
				_ = sys.GuardarDatos()
			}

		case 4:
			var alID string
			fmt.Print("Ingrese ID del Alumno a consultar: ")
			fmt.Scanln(&alID)
			sys.GenerarBoleta(alID)

		case 5:
			var min float64
			fmt.Print("Filtrar por promedio mínimo (0 para ver todos): ")
			fmt.Scanln(&min)
			sys.ListarAlumnos(min)

		case 6:
			var matID string
			fmt.Print("Ingrese ID de la Materia a reportar: ")
			fmt.Scanln(&matID)
			sys.ReportePorMateria(matID)

		case 7:
			sys.ReporteGeneral()

		default:
			fmt.Println("Opción no válida.")
		}
	}
}
