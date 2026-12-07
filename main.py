from fastapi import FastAPI

# Crear la aplicación
app = FastAPI(
    title="API de Estudiantes",
    description="Sistema de notas UJAP",
    version="1.0.0"
)

# Tu primer endpoint
@app.get("/")
def bienvenida():
    return {
        "mensaje": "¡API funcionando! 🚀",
        "version": "1.0.0"
    }
