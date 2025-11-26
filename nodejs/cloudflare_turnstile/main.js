import 'dotenv/config';
import axios from 'axios';

// Configuracion de la API de CapSolver
const CAPSOLVER_API_KEY = process.env.CAPSOLVER_API_KEY;
const CREATE_TASK_URL = 'https://api.capsolver.com/createTask';
const GET_RESULT_URL = 'https://api.capsolver.com/getTaskResult';

// Configuracion del sitio web objetivo
// Reemplaza con los valores de tu sitio objetivo
const SITE_URL = 'https://example.com';
const SITE_KEY = '0x4XXXXXXXXXXXXXXXXX'; // Clave de sitio Turnstile

async function createTask() {
    const payload = {
        clientKey: CAPSOLVER_API_KEY,
        task: {
            type: 'AntiTurnstileTaskProxyLess',
            websiteURL: SITE_URL,
            websiteKey: SITE_KEY
            // Metadatos opcionales (descomenta si es necesario):
            // metadata: {
            //     action: 'managed', // atributo data-action
            //     cdata: 'tu_cdata' // atributo data-cdata
            // }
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

    console.log('Creando tarea de resolucion de Cloudflare Turnstile...');
    console.log(`Site Key: ${SITE_KEY}`);

    const taskId = await createTask();
    console.log(`Tarea creada exitosamente! ID de tarea: ${taskId}`);

    console.log('Esperando la solucion (1-20 segundos)...');
    const solution = await getTaskResult(taskId);

    console.log('\nSolucion recibida!');
    console.log(`Token: ${solution.token}`);
    console.log(`User Agent: ${solution.userAgent}`);

    // Usa este token en el envio de tu formulario (campo cf-turnstile-response)
}

main().catch(console.error);
