import 'dotenv/config';
import axios from 'axios';

// Configuracion de la API de CapSolver
const CAPSOLVER_API_KEY = process.env.CAPSOLVER_API_KEY;
const CREATE_TASK_URL = 'https://api.capsolver.com/createTask';
const GET_RESULT_URL = 'https://api.capsolver.com/getTaskResult';

// Configuracion del sitio web objetivo
// Reemplaza con tu sitio objetivo que usa reCAPTCHA v3 Enterprise
const SITE_URL = 'https://example.com';
const SITE_KEY = 'your_site_key_here';
const PAGE_ACTION = 'submit';

async function createTask() {
    const payload = {
        clientKey: CAPSOLVER_API_KEY,
        task: {
            type: 'ReCaptchaV3EnterpriseTaskProxyLess',
            websiteURL: SITE_URL,
            websiteKey: SITE_KEY,
            pageAction: PAGE_ACTION
            // Opcional: Agregar payload enterprise si es necesario
            // enterprisePayload: {
            //     s: 'tu_valor_s_aqui'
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

    console.log('Creando tarea de resolucion de ReCaptcha V3 Enterprise...');
    console.log(`Accion de pagina: ${PAGE_ACTION}`);
    const taskId = await createTask();
    console.log(`Tarea creada exitosamente! ID de tarea: ${taskId}`);

    console.log('Esperando la solucion...');
    const solution = await getTaskResult(taskId);

    console.log('\nSolucion recibida!');
    console.log(`gRecaptchaResponse: ${solution.gRecaptchaResponse.substring(0, 100)}...`);
}

main().catch(console.error);
