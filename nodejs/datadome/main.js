import 'dotenv/config';
import axios from 'axios';

// Configuracion de la API de CapSolver
const CAPSOLVER_API_KEY = process.env.CAPSOLVER_API_KEY;
const CREATE_TASK_URL = 'https://api.capsolver.com/createTask';
const GET_RESULT_URL = 'https://api.capsolver.com/getTaskResult';

// Configuracion del sitio web objetivo
// Reemplaza con tu URL real del captcha de DataDome (debe contener el parametro t=fe)
const CAPTCHA_URL = 'https://geo.captcha-delivery.com/captcha/?initialCid=yourCid&t=fe&...';

// Tu proxy (requerido para DataDome)
// Formato: host:puerto:usuario:contraseña
const PROXY = process.env.PROXY || 'host:puerto:usuario:contraseña';

// El user agent debe coincidir entre la peticion API y tu navegador/peticion real
const USER_AGENT = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36';

async function createTask() {
    const payload = {
        clientKey: CAPSOLVER_API_KEY,
        task: {
            type: 'DatadomeSliderTask',
            captchaUrl: CAPTCHA_URL,
            proxy: PROXY,
            userAgent: USER_AGENT
        }
    };

    const response = await axios.post(CREATE_TASK_URL, payload);
    const result = response.data;

    if (result.errorId !== 0) {
        throw new Error(`Error al crear la tarea: ${result.errorDescription}`);
    }

    return result.taskId;
}

async function getTaskResult(taskId) {
    const payload = {
        clientKey: CAPSOLVER_API_KEY,
        taskId: taskId
    };

    while (true) {
        const response = await axios.post(GET_RESULT_URL, payload);
        const result = response.data;

        if (result.errorId !== 0) {
            throw new Error(`Error al obtener el resultado: ${result.errorDescription}`);
        }

        if (result.status === 'ready') {
            return result.solution;
        } else if (result.status === 'failed') {
            throw new Error('La tarea fallo');
        } else if (result.status === 'processing') {
            console.log('La tarea aun se esta procesando, esperando...');
            await new Promise(resolve => setTimeout(resolve, 2000));
        } else {
            throw new Error(`Estado desconocido: ${result.status}`);
        }
    }
}

async function main() {
    if (!CAPSOLVER_API_KEY) {
        console.log('Error: CAPSOLVER_API_KEY no encontrada en el archivo .env');
        console.log('Por favor, crea un archivo .env con tu clave API:');
        console.log('CAPSOLVER_API_KEY=tu_clave_api_aqui');
        return;
    }

    console.log('Creando tarea de resolucion de DataDome Slider...');
    console.log(`Usando proxy: ${PROXY}`);
    console.log(`Usando user agent: ${USER_AGENT}`);

    const taskId = await createTask();
    console.log(`Tarea creada exitosamente! ID de tarea: ${taskId}`);

    console.log('Esperando la solucion (puede tomar 1-20 segundos)...');
    const solution = await getTaskResult(taskId);

    console.log('\nSolucion recibida!');
    console.log(`Cookie de DataDome: ${solution.cookie}`);

    // Ahora puedes usar esta cookie en tus peticiones para evadir DataDome
    // Ejemplo:
    // const cookies = { datadome: solution.cookie };
    // const headers = { 'User-Agent': USER_AGENT };
}

main().catch(console.error);
