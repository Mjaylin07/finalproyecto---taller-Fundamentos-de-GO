# Proyecto Final: Fundamentos de GO

Robusta solución de backend basada en consola desarrollada en el lenguaje Go (Golang) para la administración, control y seguimiento del rendimiento académico de entidades educativas. El sistema implementa una arquitectura desacoplada mediante el patrón de diseño Data Access Object (DAO), garantiz%ando una separación limpia entre las estructuras de datos y la capa de lógica de negocio.

## 1. Instrucciones de Compilación y Uso

### Prerrequisitos de Entorno
* **Go Runtime**: Versión 1.18 o superior instalada de forma local.
* **Variables de Entorno**: Configuración correcta de `$GOPATH` y `$GOROOT`.

### Compilación del Binario (Producción)
Para generar un binario optimizado y libre de símbolos de depuración, ejecute el siguiente comando en la raíz del proyecto:

```bash
go build -ldflags="-s -w" -o school_engine main.go

Inicialización del Sistema
Ejecución del binario compilado (Recomendado):

Bash
./school_engine
Ejecución en modo desarrollo (Interpretado):

Bash
go run main.go

2. Casos de Uso y Salida Esperada
Interfaz de Línea de Comandos (CLI)
Al inicializar el motor del sistema, se despliega el menú interactivo de administración central de forma síncrona en la terminal de usuario.

Entrada:

Bash
./school_engine
Salida Esperada:

Plaintext
=== SISTEMA DE CONTROL ESCOLAR ===
1. Registrar Alumno
2. Registrar Materia
3. Registrar Calificación
4. Generar Boleta de Alumno
5. Reporte de Alumnos por Promedio Mínimo
6. Salir
Seleccione una opción: 
Generación de Reportes Académicos (Boleta de Calificaciones)
Procesamiento analítico de la carga horaria, créditos y calificaciones asociadas a un identificador único de estudiante.

Entrada (Navegación de menú): 4 -> ID del Alumno: 101

Salida Esperada:

Plaintext
=== BOLETA DE CALIFICACIONES ===
ID Alumno: 101
Nombre: Africa Aylin Mujica Garcia
--------------------------------------------------
Materia                  Créditos    Calificación
--------------------------------------------------
Programacion II          8           9.5
Estructuras de Datos     8           8.7
--------------------------------------------------
Promedio General: 9.10
==================================================

3. Modelo de Concurrencia y Arquitectura Multi-hilo
Para maximizar el rendimiento en operaciones de Entrada/Salida (I/O) y evitar cuellos de botella durante la persistencia o lectura masiva de archivos en formato JSON, el sistema delega las tareas intensivas a subprocesos ligeros gestionados por el planificador de Go (Go Scheduler).

Primitivas de Sincronización Empleadas
sync.WaitGroup (Control de Ciclo de Vida)
Durante la generación masiva de reportes o la lectura en paralelo del directorio data/, se inicializa un contador síncrono mediante un sync.WaitGroup. Cada subproceso (goroutine) notifica su finalización invocando el método .Done(), bloqueando el hilo principal con .Wait() únicamente hasta que la totalidad de los datos residan en memoria de forma segura.

Canales Nativos (Manejo de Flujo de Datos Seguro)
La comunicación entre los hilos de lectura y los agregadores de métricas se realiza de manera asíncrona mediante canales de comunicación (chan). Este enfoque de paso de mensajes previene de forma nativa la existencia de condiciones de carrera (race conditions), permitiendo un procesamiento thread-safe concurrente sin la penalización de rendimiento asociada al bloqueo exclusivo de memoria por exclusión mutua (Mutex).