package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// CreateTaskRequest representa la carga útil de solicitud para crear una tarea
type CreateTaskRequest struct {
	ClientKey string      `json:"clientKey"`
	Task      interface{} `json:"task"`
}

// VisionEngineTask representa una tarea VisionEngine (síncrona)
type VisionEngineTask struct {
	Type   string `json:"type"`
	Module string `json:"module"`
	Image  string `json:"image"`
}

// VisionEngineResponse representa la respuesta síncrona
type VisionEngineResponse struct {
	ErrorID          int    `json:"errorId"`
	ErrorCode        string `json:"errorCode"`
	ErrorDescription string `json:"errorDescription"`
	Solution         struct {
		Box      []int  `json:"box"`
		Objects  []int  `json:"objects"`
		Answer   string `json:"answer"`
	} `json:"solution"`
	TaskID string `json:"taskId"`
}

// loadEnv carga las variables de entorno desde el archivo .env
func loadEnv() error {
	file, err := os.Open(".env")
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			os.Setenv(parts[0], parts[1])
		}
	}
	return scanner.Err()
}

// createVisionEngineTask crea y obtiene el resultado inmediatamente
func createVisionEngineTask(apiKey string, task interface{}) (*VisionEngineResponse, error) {
	url := "https://api.capsolver.com/createTask"

	payload := CreateTaskRequest{
		ClientKey: apiKey,
		Task:      task,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result VisionEngineResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.ErrorID != 0 {
		return nil, fmt.Errorf("error al crear la tarea: %s - %s", result.ErrorCode, result.ErrorDescription)
	}

	return &result, nil
}

func main() {
	// Cargar variables de entorno
	if err := loadEnv(); err != nil {
		fmt.Printf("Advertencia: No se pudo cargar el archivo .env: %v\n", err)
	}

	apiKey := os.Getenv("CAPSOLVER_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: CAPSOLVER_API_KEY no está configurado")
		return
	}

	// Crear tarea VisionEngine (síncrona - no se necesita consultar)
	task := VisionEngineTask{
		Type:   "VisionEngine",
		Module: "queueit",
		Image:  "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQH/2wBDAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQH/wAARCAAfADsDASIAAhEBAxEB/8QAHwAAAQUBAQEBAQEAAAAAAAAAAAECAwQFBgcICQoL/8QAtRAAAgEDAwIEAwUFBAQAAAF9AQIDAAQRBRIhMUEGE1FhByJxFDKBkaEII0KxwRVS0fAkM2JyggkKFhcYGRolJicoKSo0NTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uHi4+Tl5ufo6erx8vP09fb3+Pn6/8QAHwEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoL/8QAtREAAgECBAQDBAcFBAQAAQJ3AAECAxEEBSExBhJBUQdhcRMiMoEIFEKRobHBCSMzUvAVYnLRChYkNOEl8RcYGRomJygpKjU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6goOEhYaHiImKkpOUlbaXmJmaoqOkpaanqKmqsrO0tba3uLm6wsPExcbHyMnK0tPU1dbX2Nna4uPk5ebn6Onq8vP09fb3+Pn6/9oADAMBAAIRAxEAPwD+/iiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigD/2Q==",
	}

	fmt.Println("Creando tarea VisionEngine (síncrona - no se necesita consultar)...")
	result, err := createVisionEngineTask(apiKey, task)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("¡Solución recibida inmediatamente!")
	fmt.Printf("ID de tarea: %s\n", result.TaskID)
	fmt.Printf("Box: %v\n", result.Solution.Box)
	fmt.Printf("Objetos: %v\n", result.Solution.Objects)
	fmt.Printf("Respuesta: %s\n", result.Solution.Answer)
}
