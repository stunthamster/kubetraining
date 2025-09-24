package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type PageData struct {
	Title       string
	BackendURL  string
	ServiceName string
}

type BackendResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Hostname  string    `json:"hostname"`
	Counter   int       `json:"counter"`
}

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>{{.Title}}</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background-color: #f0f0f0;
        }
        .container {
            background-color: white;
            border-radius: 10px;
            padding: 30px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            border-bottom: 2px solid #4CAF50;
            padding-bottom: 10px;
        }
        .status {
            background-color: #e8f5e9;
            border-left: 4px solid #4CAF50;
            padding: 15px;
            margin: 20px 0;
        }
        .response {
            background-color: #f5f5f5;
            border-radius: 5px;
            padding: 15px;
            margin: 20px 0;
            font-family: 'Courier New', monospace;
        }
        button {
            background-color: #4CAF50;
            color: white;
            padding: 10px 20px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 16px;
        }
        button:hover {
            background-color: #45a049;
        }
        .error {
            background-color: #ffebee;
            border-left: 4px solid #f44336;
            padding: 15px;
            margin: 20px 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>{{.Title}}</h1>
        <div class="status">
            <h2>Service: {{.ServiceName}}</h2>
            <p>This frontend service communicates with the backend API service.</p>
            <p>Backend URL: <code>{{.BackendURL}}</code></p>
        </div>

        <button onclick="callBackend()">Call Backend API</button>

        <div id="result"></div>
    </div>

    <script>
        async function callBackend() {
            const resultDiv = document.getElementById('result');
            resultDiv.innerHTML = '<div class="response">Loading...</div>';

            try {
                const response = await fetch('/api/proxy');

                if (!response.ok) {
                    throw new Error('HTTP error! status: ' + response.status);
                }

                const data = await response.json();

                if (data.error) {
                    resultDiv.innerHTML = '<div class="error">' +
                        '<h3>Backend Error:</h3>' +
                        '<p>' + data.error + '</p>' +
                        '</div>';
                } else {
                    resultDiv.innerHTML = '<div class="response">' +
                        '<h3>Backend Response:</h3>' +
                        '<pre>' + JSON.stringify(data, null, 2) + '</pre>' +
                        '</div>';
                }
            } catch (error) {
                resultDiv.innerHTML = '<div class="error">' +
                    '<h3>Error:</h3>' +
                    '<p>' + error.message + '</p>' +
                    '</div>';
            }
        }
    </script>
</body>
</html>
`

func indexHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Index request from %s", r.RemoteAddr)

	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://backend-service:8080"
	}

	data := PageData{
		Title:       "Kubernetes Training Frontend",
		BackendURL:  backendURL,
		ServiceName: "frontend-app",
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)
}

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://backend-service:8080"
	}

	log.Printf("Proxying request to backend: %s", backendURL)

	resp, err := http.Get(backendURL + "/api/data")
	if err != nil {
		log.Printf("Error calling backend: %v", err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("Backend connection failed: %v", err),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Error reading backend response",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status":  "healthy",
		"service": "frontend",
		"version": "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/proxy", proxyHandler)
	http.HandleFunc("/health", healthHandler)

	log.Printf("Frontend server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}