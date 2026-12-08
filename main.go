// Jonathan Roca 31.755.191
// Gabriel Espinoza 27.355.657
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const archivo = "tasks.json"

const (
	estadoTodo       = "todo"
	estadoEnProgreso = "in-progress"
	estadoHecho      = "done"
)

// Tarea representa una tarea almacenada en el archivo JSON.
type Tarea struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// ---------- Persistencia ----------

func cargarTareas() ([]Tarea, error) {
	datos, err := os.ReadFile(archivo)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(archivo, []byte("[]"), 0o644); err != nil {
			return nil, fmt.Errorf("no se pudo crear %s: %w", archivo, err)
		}
		return []Tarea{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer %s: %w", archivo, err)
	}
	if strings.TrimSpace(string(datos)) == "" {
		return []Tarea{}, nil
	}
	var tareas []Tarea
	if err := json.Unmarshal(datos, &tareas); err != nil {
		return nil, fmt.Errorf("el archivo %s está dañado o tiene un formato inválido (%v). Corrígelo o elimínalo para empezar de nuevo", archivo, err)
	}
	if tareas == nil {
		tareas = []Tarea{}
	}
	return tareas, nil
}

func guardarTareas(tareas []Tarea) error {
	datos, err := json.MarshalIndent(tareas, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(archivo, datos, 0o644); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", archivo, err)
	}
	return nil
}

// ---------- Utilidades ----------

func siguienteID(tareas []Tarea) int {
	max := 0
	for _, t := range tareas {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func parsearID(args []string) (int, error) {
	if len(args) < 1 {
		return 0, errors.New("debes indicar el ID de la tarea")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ID inválido: %q. Debe ser un número entero positivo", args[0])
	}
	return id, nil
}

func buscarIndice(tareas []Tarea, id int) (int, error) {
	for i, t := range tareas {
		if t.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no existe ninguna tarea con ID %d", id)
}

func validarDescripcion(args []string, pos int) (string, error) {
	if len(args) <= pos || strings.TrimSpace(args[pos]) == "" {
		return "", errors.New("debes indicar la descripción de la tarea entre comillas")
	}
	return strings.TrimSpace(args[pos]), nil
}

// ---------- Comandos ----------

func agregar(args []string) error {
	desc, err := validarDescripcion(args, 0)
	if err != nil {
		return err
	}
	tareas, err := cargarTareas()
	if err != nil {
		return err
	}
	ahora := time.Now()
	t := Tarea{
		ID:          siguienteID(tareas),
		Description: desc,
		Status:      estadoTodo,
		CreatedAt:   ahora,
		UpdatedAt:   ahora,
	}
	tareas = append(tareas, t)
	if err := guardarTareas(tareas); err != nil {
		return err
	}
	fmt.Printf("Tarea agregada exitosamente (ID: %d)\n", t.ID)
	return nil
}

func actualizar(args []string) error {
	id, err := parsearID(args)
	if err != nil {
		return err
	}
	desc, err := validarDescripcion(args, 1)
	if err != nil {
		return err
	}
	tareas, err := cargarTareas()
	if err != nil {
		return err
	}
	i, err := buscarIndice(tareas, id)
	if err != nil {
		return err
	}
	tareas[i].Description = desc
	tareas[i].UpdatedAt = time.Now()
	if err := guardarTareas(tareas); err != nil {
		return err
	}
	fmt.Printf("Tarea %d actualizada.\n", id)
	return nil
}

func eliminar(args []string) error {
	id, err := parsearID(args)
	if err != nil {
		return err
	}
	tareas, err := cargarTareas()
	if err != nil {
		return err
	}
	i, err := buscarIndice(tareas, id)
	if err != nil {
		return err
	}
	tareas = append(tareas[:i], tareas[i+1:]...)
	if err := guardarTareas(tareas); err != nil {
		return err
	}
	fmt.Printf("Tarea %d eliminada.\n", id)
	return nil
}

func cambiarEstado(args []string, estado string) error {
	id, err := parsearID(args)
	if err != nil {
		return err
	}
	tareas, err := cargarTareas()
	if err != nil {
		return err
	}
	i, err := buscarIndice(tareas, id)
	if err != nil {
		return err
	}
	tareas[i].Status = estado
	tareas[i].UpdatedAt = time.Now()
	if err := guardarTareas(tareas); err != nil {
		return err
	}
	fmt.Printf("Tarea %d marcada como %q.\n", id, estado)
	return nil
}

func listar(args []string) error {
	filtro := ""
	if len(args) > 0 {
		filtro = args[0]
		if filtro != estadoTodo && filtro != estadoEnProgreso && filtro != estadoHecho {
			return fmt.Errorf("filtro inválido: %q. Opciones: %s, %s, %s", filtro, estadoTodo, estadoEnProgreso, estadoHecho)
		}
	}
	tareas, err := cargarTareas()
	if err != nil {
		return err
	}
	encontradas := 0
	for _, t := range tareas {
		if filtro != "" && t.Status != filtro {
			continue
		}
		encontradas++
		fmt.Printf("[%d] %s\n", t.ID, t.Description)
		fmt.Printf("     Estado: %s | Creada: %s | Actualizada: %s\n",
			t.Status,
			t.CreatedAt.Format("02/01/2006 15:04"),
			t.UpdatedAt.Format("02/01/2006 15:04"))
	}
	if encontradas == 0 {
		if filtro != "" {
			fmt.Printf("No hay tareas con estado %q.\n", filtro)
		} else {
			fmt.Println("No hay tareas registradas.")
		}
	}
	return nil
}

func ayuda() {
	fmt.Println(`Uso: task-cli <comando> [argumentos]

Comandos:
  add "descripción"            Agrega una tarea
  update <id> "descripción"    Actualiza la descripción de una tarea
  delete <id>                  Elimina una tarea
  mark-in-progress <id>        Marca una tarea como en progreso
  mark-done <id>               Marca una tarea como realizada
  list                         Lista todas las tareas
  list todo                    Lista las tareas pendientes
  list in-progress             Lista las tareas en progreso
  list done                    Lista las tareas realizadas`)
}

// ---------- Main ----------

func main() {
	if len(os.Args) < 2 {
		ayuda()
		return
	}
	comando, args := os.Args[1], os.Args[2:]

	var err error
	switch comando {
	case "add":
		err = agregar(args)
	case "update":
		err = actualizar(args)
	case "delete":
		err = eliminar(args)
	case "mark-in-progress":
		err = cambiarEstado(args, estadoEnProgreso)
	case "mark-done":
		err = cambiarEstado(args, estadoHecho)
	case "list":
		err = listar(args)
	case "help", "--help", "-h":
		ayuda()
	default:
		err = fmt.Errorf("comando desconocido: %q. Usa \"help\" para ver los comandos", comando)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
