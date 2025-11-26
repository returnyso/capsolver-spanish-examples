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

// GeeTestV4Task representa una tarea GeeTestTaskProxyLess para la versión 4
type GeeTestV4Task struct {
	Type       string `json:"type"`
	WebsiteURL string `json:"websiteURL"`
	CaptchaID  string `json:"captchaId"`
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
		CaptchaID     string `json:"captcha_id"`
		LotNumber     string `json:"lot_number"`
		PassToken     string `json:"pass_token"`
		GenTime       string `json:"gen_time"`
		CaptchaOutput string `json:"captcha_output"`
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

	// Crear tarea GeeTestTaskProxyLess (versión 4)
	task := GeeTestV4Task{
		Type:       "GeeTestTaskProxyLess",
		WebsiteURL: "https://www.geetest.com/demo/gt4-click.html",
		CaptchaID:  "e392e1d7fd421dc63325744d5a2b9c73",
	}

	fmt.Println("Creando tarea GeeTest V4...")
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
			fmt.Printf("Captcha ID: %s\n", result.Solution.CaptchaID)
			fmt.Printf("Lot Number: %s\n", result.Solution.LotNumber)
			fmt.Printf("Pass Token: %s\n", result.Solution.PassToken)
			fmt.Printf("Gen Time: %s\n", result.Solution.GenTime)
			fmt.Printf("Captcha Output: %s\n", result.Solution.CaptchaOutput)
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
