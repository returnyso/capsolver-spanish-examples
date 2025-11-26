import 'dotenv/config';
import axios from 'axios';
import { readFileSync } from 'fs';

// Configuracion de la API de CapSolver
const CAPSOLVER_API_KEY = process.env.CAPSOLVER_API_KEY;
const CREATE_TASK_URL = 'https://api.capsolver.com/createTask';

/**
 * Resolver un captcha de imagen usando OCR.
 * @param {Object} options - Objeto de opciones
 * @param {string} options.imagePath - Ruta al archivo de imagen
 * @param {string} options.imageBase64 - Imagen codificada en Base64 (alternativa a imagePath)
 * @param {string} options.module - Modulo de reconocimiento - "common" para OCR general, "number" solo para numeros
 * @returns {Promise<string|string[]>} El texto reconocido o array de respuestas
 */
async function solveImageToText({ imagePath, imageBase64, module = 'common' }) {
    // Obtener imagen en base64
    if (imagePath) {
        const imageBuffer = readFileSync(imagePath);
        imageBase64 = imageBuffer.toString('base64');
    }

    if (!imageBase64) {
        throw new Error('Se debe proporcionar imagePath o imageBase64');
    }

    const payload = {
        clientKey: CAPSOLVER_API_KEY,
        task: {
            type: 'ImageToTextTask',
            body: imageBase64,
            module: module
        }
    };

    // ImageToTextTask devuelve el resultado directamente (no necesita polling)
    const response = await axios.post(CREATE_TASK_URL, payload);
    const result = response.data;

    if (result.errorId !== 0) {
        throw new Error(`Error al resolver: ${result.errorDescription}`);
    }

    const solution = result.solution || {};

    // El modulo "number" devuelve un array de respuestas, "common" devuelve texto
    if (module === 'number') {
        return solution.answers || [];
    }
    return solution.text || '';
}

async function main() {
    if (!CAPSOLVER_API_KEY) {
        console.log('Error: CAPSOLVER_API_KEY no encontrada en el archivo .env');
        console.log('Por favor, crea un archivo .env con tu clave API:');
        console.log('CAPSOLVER_API_KEY=tu_clave_api_aqui');
        return;
    }

    // Ejemplo con cadena base64 (reemplaza con tu imagen real)
    const exampleBase64 = 'TU_IMAGEN_BASE64_AQUI';

    console.log('Resolviendo captcha de imagen...');
    console.log('Modulo: common (OCR general)');

    try {
        // Ejemplo 1: Usando cadena base64
        // const text = await solveImageToText({ imageBase64: exampleBase64 });

        // Ejemplo 2: Usando ruta de archivo
        // const text = await solveImageToText({ imagePath: 'captcha.png' });

        // Ejemplo 3: Usando modulo number para captchas numericos
        // const answers = await solveImageToText({ imageBase64: exampleBase64, module: 'number' });

        console.log('\nPara usar este script:');
        console.log('1. Reemplaza exampleBase64 con tu imagen base64 real');
        console.log('2. O usa el parametro imagePath con una ruta de archivo');
        console.log('3. Descomenta una de las llamadas a solveImageToText() de arriba');

    } catch (error) {
        console.error(`Error: ${error.message}`);
    }
}

main();

export { solveImageToText };
