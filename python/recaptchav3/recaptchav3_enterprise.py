import os
import time
import requests
from dotenv import load_dotenv

# Cargar variables de entorno desde el archivo .env
load_dotenv()

# Configuracion de la API de CapSolver
CAPSOLVER_API_KEY = os.getenv("CAPSOLVER_API_KEY")
CREATE_TASK_URL = "https://api.capsolver.com/createTask"
GET_RESULT_URL = "https://api.capsolver.com/getTaskResult"

# Configuracion del sitio web objetivo
# Reemplaza con tu sitio objetivo que usa reCAPTCHA v3 Enterprise
SITE_URL = "https://example.com"
SITE_KEY = "your_site_key_here"
PAGE_ACTION = "submit"


def create_task():
    """Crear una tarea de resolucion de ReCaptcha V3 Enterprise."""
    payload = {
        "clientKey": CAPSOLVER_API_KEY,
        "task": {
            "type": "ReCaptchaV3EnterpriseTaskProxyLess",
            "websiteURL": SITE_URL,
            "websiteKey": SITE_KEY,
            "pageAction": PAGE_ACTION,
            # Opcional: Agregar payload enterprise si es necesario
            # "enterprisePayload": {
            #     "s": "tu_valor_s_aqui"
            # }
        }
    }

    response = requests.post(CREATE_TASK_URL, json=payload)
    result = response.json()

    if result.get("errorId") != 0:
        raise Exception(f"Error al crear la tarea: {result.get('errorDescription')}")

    return result.get("taskId")


def get_task_result(task_id):
    """Consultar el resultado de la tarea hasta que este listo."""
    payload = {
        "clientKey": CAPSOLVER_API_KEY,
        "taskId": task_id
    }

    while True:
        response = requests.post(GET_RESULT_URL, json=payload)
        result = response.json()

        if result.get("errorId") != 0:
            raise Exception(f"Error al obtener el resultado: {result.get('errorDescription')}")

        status = result.get("status")

        if status == "ready":
            return result.get("solution")
        elif status == "processing":
            print("La tarea aun se esta procesando, esperando...")
            time.sleep(2)
        else:
            raise Exception(f"Estado desconocido: {status}")


def main():
    if not CAPSOLVER_API_KEY:
        print("Error: CAPSOLVER_API_KEY no encontrada en el archivo .env")
        print("Por favor, crea un archivo .env con tu clave API:")
        print("CAPSOLVER_API_KEY=tu_clave_api_aqui")
        return

    print("Creando tarea de resolucion de ReCaptcha V3 Enterprise...")
    print(f"Accion de pagina: {PAGE_ACTION}")

    task_id = create_task()
    print(f"Tarea creada exitosamente! ID de tarea: {task_id}")

    print("Esperando la solucion...")
    solution = get_task_result(task_id)

    print("\nSolucion recibida!")
    print(f"gRecaptchaResponse: {solution.get('gRecaptchaResponse')[:100]}...")


if __name__ == "__main__":
    main()
