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
	"time"
)

// CreateTaskRequest representa la carga útil de solicitud para crear una tarea
type CreateTaskRequest struct {
	ClientKey string      `json:"clientKey"`
	Task      interface{} `json:"task"`
}

// GeeTestV3Task representa una tarea GeeTestTaskProxyLess para la versión 3
type GeeTestV3Task struct {
	Type       string `json:"type"`
	WebsiteURL string `json:"websiteURL"`
	GT         string `json:"gt"`
	Challenge  string `json:"challenge"`
}

// CreateTaskResponse representa la respuesta de crear una tarea
type CreateTaskResponse struct {
	ErrorID          int    `json:"errorId"`
	ErrorCode        string `json:"errorCode"`
	ErrorDescription string `json:"errorDescription"`
	TaskID           string `json:"taskId"`
}

// GetTaskResultRequest representa la carga útil de solicitud para obtener el resultado de la tarea
type GetTaskResultRequest struct {
	ClientKey string `json:"clientKey"`
	TaskID    string `json:"taskId"`
}

// GetTaskResultResponse representa la respuesta de obtener el resultado de la tarea
type GetTaskResultResponse struct {
	ErrorID          int    `json:"errorId"`
	ErrorCode        string `json:"errorCode"`
	ErrorDescription string `json:"errorDescription"`
	Status           string `json:"status"`
	Solution         struct {
		Challenge  string `json:"challenge"`
		Validate   string `json:"validate"`
		Seccode    string `json:"seccode"`
	} `json:"solution"`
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

// createTask crea una nueva tarea de resolución de captcha
func createTask(apiKey string, task interface{}) (string, error) {
	url := "https://api.capsolver.com/createTask"

	payload := CreateTaskRequest{
		ClientKey: apiKey,
		Task:      task,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result CreateTaskResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.ErrorID != 0 {
		return "", fmt.Errorf("error al crear la tarea: %s - %s", result.ErrorCode, result.ErrorDescription)
	}

	return result.TaskID, nil
}

// getTaskResult recupera el resultado de una tarea de resolución de captcha
func getTaskResult(apiKey, taskID string) (*GetTaskResultResponse, error) {
	url := "https://api.capsolver.com/getTaskResult"

	payload := GetTaskResultRequest{
		ClientKey: apiKey,
		TaskID:    taskID,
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

	var result GetTaskResultResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.ErrorID != 0 {
		return nil, fmt.Errorf("error al obtener el resultado de la tarea: %s - %s", result.ErrorCode, result.ErrorDescription)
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

	// Crear tarea GeeTestTaskProxyLess (versión 3)
	task := GeeTestV3Task{
		Type:       "GeeTestTaskProxyLess",
		WebsiteURL: "https://www.geetest.com/demo/slide-bind.html",
		GT:         "647f5ed2ed8acb4be36784e01556bb71",
		Challenge:  "12345678abc90123d45678ef90123a456b",
	}

	fmt.Println("Creando tarea GeeTest V3...")
	taskID, err := createTask(apiKey, task)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Tarea creada con éxito. ID de tarea: %s\n", taskID)
	fmt.Println("Esperando la solución...")

	// Consultar el resultado
	maxAttempts := 60
	for i := 0; i < maxAttempts; i++ {
		time.Sleep(2 * time.Second)

		result, err := getTaskResult(apiKey, taskID)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		if result.Status == "ready" {
			fmt.Println("\n¡Solución recibida!")
			fmt.Printf("Challenge: %s\n", result.Solution.Challenge)
			fmt.Printf("Validate: %s\n", result.Solution.Validate)
			fmt.Printf("Seccode: %s\n", result.Solution.Seccode)
			return
		} else if result.Status == "processing" {
			fmt.Print(".")
		} else {
			fmt.Printf("\nEstado inesperado: %s\n", result.Status)
			return
		}
	}

	fmt.Println("\nTiempo de espera agotado: La tarea tardó demasiado en completarse")
}
