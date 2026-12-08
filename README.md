# Tarea-LP

Repositorio de proyectos y asignaciones de la materia **Lenguajes de Programación**, organizado por ramas independientes para cada entrega.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3776AB?style=for-the-badge&logo=python&logoColor=white)
![JSON](https://img.shields.io/badge/JSON-000000?style=for-the-badge&logo=json&logoColor=white)

---

## Estado de los Proyectos

| Proyecto | Rama | Lenguaje | Estado | Descripción breve |
| :--- | :--- | :--- | :--- | :--- |
| **Task Tracker** | `tarea-task-tracker` | Go | Completado | Aplicación CLI para gestionar tareas locales mediante almacenamiento persistente en `tasks.json`. |
| **API Básica** | `main` *(en desarrollo)* | Python | En proceso | Servicio backend inicial estructurado a partir de `main.py`. |

---

## Guía de Ejecución: Task Tracker

### Requisitos previos
* Tener instalado **Go** (1.20 o superior) o utilizar directamente el ejecutable compilado (`task-cli.exe` en Windows).

### 1. Clonar el repositorio y cambiar a la rama del proyecto

```bash
git clone [https://github.com/JonRD595/Tarea-LP.git](https://github.com/JonRD595/Tarea-LP.git)
cd Tarea-LP
git checkout tarea-task-tracker
```

### 2. Ejecutar el programa. 

``` go run main.go [comando] <argumentos>```

**Otra alternativa:**
Compilar y ejecutar el binario.
```go build -o task-cli```
```./task-cli <comando> [argumentos]```
