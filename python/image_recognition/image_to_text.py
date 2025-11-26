import os
import base64
import requests
from dotenv import load_dotenv

# Cargar variables de entorno desde el archivo .env
load_dotenv()

# Configuracion de la API de CapSolver
CAPSOLVER_API_KEY = os.getenv("CAPSOLVER_API_KEY")
CREATE_TASK_URL = "https://api.capsolver.com/createTask"


def solve_image_to_text(image_path=None, image_base64=None, module="common"):
    """
    Resolver un captcha de imagen usando OCR.

    Args:
        image_path: Ruta al archivo de imagen
        image_base64: Imagen codificada en Base64 (alternativa a image_path)
        module: Modulo de reconocimiento - "common" para OCR general, "number" solo para numeros

    Returns:
        El texto reconocido
    """
    # Obtener imagen en base64
    if image_path:
        with open(image_path, "rb") as f:
            image_base64 = base64.b64encode(f.read()).decode("utf-8")

    if not image_base64:
        raise ValueError("Se debe proporcionar image_path o image_base64")

    payload = {
        "clientKey": CAPSOLVER_API_KEY,
        "task": {
            "type": "ImageToTextTask",
            "body": image_base64,
            "module": module
        }
    }

    # ImageToTextTask devuelve el resultado directamente (no necesita polling)
    response = requests.post(CREATE_TASK_URL, json=payload)
    result = response.json()

    if result.get("errorId") != 0:
        raise Exception(f"Error al resolver: {result.get('errorDescription')}")

    solution = result.get("solution", {})

    # El modulo "number" devuelve un array de respuestas, "common" devuelve texto
    if module == "number":
        return solution.get("answers", [])
    return solution.get("text", "")


def main():
    if not CAPSOLVER_API_KEY:
        print("Error: CAPSOLVER_API_KEY no encontrada en el archivo .env")
        print("Por favor, crea un archivo .env con tu clave API:")
        print("CAPSOLVER_API_KEY=tu_clave_api_aqui")
        return

    # Ejemplo con cadena base64 (reemplaza con tu imagen real)
    # Para probar, puedes usar una imagen de captcha real
    example_base64 = "TU_IMAGEN_BASE64_AQUI"

    print("Resolviendo captcha de imagen...")
    print("Modulo: common (OCR general)")

    try:
        # Ejemplo 1: Usando cadena base64
        # text = solve_image_to_text(image_base64=example_base64)

        # Ejemplo 2: Usando ruta de archivo
        # text = solve_image_to_text(image_path="captcha.png")

        # Ejemplo 3: Usando modulo number para captchas numericos
        # answers = solve_image_to_text(image_base64=example_base64, module="number")

        print("\nPara usar este script:")
        print("1. Reemplaza example_base64 con tu imagen base64 real")
        print("2. O usa el parametro image_path con una ruta de archivo")
        print("3. Descomenta una de las llamadas a solve_image_to_text() de arriba")

    except Exception as e:
        print(f"Error: {e}")


if __name__ == "__main__":
    main()
