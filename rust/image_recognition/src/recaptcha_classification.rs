use reqwest::blocking::Client;
use serde::{Deserialize, Serialize};
use std::env;

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct CreateTaskRequest {
    client_key: String,
    task: Task,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Task {
    #[serde(rename = "type")]
    task_type: String,
    image: String,
    question: String,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct CreateTaskResponse {
    error_id: i32,
    error_code: Option<String>,
    error_description: Option<String>,
    solution: Option<Solution>,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct Solution {
    has_object: bool,
}

fn main() {
    // Cargar variables de entorno
    dotenvy::dotenv().ok();
    let api_key = env::var("CAPSOLVER_API_KEY").expect("CAPSOLVER_API_KEY debe estar configurado");

    let client = Client::new();
    let base_url = "https://api.capsolver.com";

    // Imagen de ejemplo en base64 (este es un marcador de posición pequeño - reemplazar con imagen real)
    let base64_image = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==";

    println!("Creando tarea ReCaptchaV2Classification (sincrónica - sin consultas)...");

    let create_request = CreateTaskRequest {
        client_key: api_key.clone(),
        task: Task {
            task_type: "ReCaptchaV2Classification".to_string(),
            image: base64_image.to_string(),
            question: "Please select all images containing traffic lights".to_string(),
        },
    };

    let create_response = client
        .post(format!("{}/createTask", base_url))
        .json(&create_request)
        .send()
        .expect("Error al enviar la solicitud")
        .json::<CreateTaskResponse>()
        .expect("Error al analizar la respuesta");

    if create_response.error_id != 0 {
        eprintln!(
            "Error al crear la tarea: {} - {}",
            create_response.error_code.unwrap_or_default(),
            create_response.error_description.unwrap_or_default()
        );
        return;
    }

    // Para ReCaptchaV2Classification, la solución se devuelve inmediatamente
    let solution = create_response.solution.expect("No se devolvió solución");
    println!("¡Tarea completada con éxito!");
    println!("Has Object: {}", solution.has_object);
}
