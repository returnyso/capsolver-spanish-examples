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

# Configuracion del sitio web objetivo para Geetest V4
# Reemplaza con los valores de tu sitio objetivo
SITE_URL = "https://example.com"
CAPTCHA_ID = "your_captcha_id_here"  # Requerido para V4


def create_task():
    """Crear una tarea de resolucion de Geetest V4."""
    payload = {
        "clientKey": CAPSOLVER_API_KEY,
        "task": {
            "type": "GeeTestTaskProxyLess",
            "websiteURL": SITE_URL,
            "captchaId": CAPTCHA_ID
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

    print("Creando tarea de resolucion de Geetest V4...")
    print(f"Captcha ID: {CAPTCHA_ID}")

    task_id = create_task()
    print(f"Tarea creada exitosamente! ID de tarea: {task_id}")

    print("Esperando la solucion...")
    solution = get_task_result(task_id)

    print("\nSolucion recibida!")
    print(f"captcha_id: {solution.get('captcha_id')}")
    print(f"captcha_output: {solution.get('captcha_output')}")
    print(f"gen_time: {solution.get('gen_time')}")
    print(f"lot_number: {solution.get('lot_number')}")
    print(f"pass_token: {solution.get('pass_token')}")
    print(f"risk_type: {solution.get('risk_type')}")

    # Usa estos valores en el envio del formulario de tu sitio objetivo


if __name__ == "__main__":
    main()
