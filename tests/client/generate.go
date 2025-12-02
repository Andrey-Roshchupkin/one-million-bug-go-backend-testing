package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	swaggerFile := os.Getenv("SWAGGER_FILE")
	if swaggerFile == "" {
		serverType := os.Getenv("SERVER_TYPE")
		if serverType == "" {
			serverType = "fixed"
		}
		swaggerFile = fmt.Sprintf("../../server-%s/docs/swagger.json", serverType)
	}

	absPath, err := filepath.Abs(swaggerFile)
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		log.Fatalf("Swagger file not found: %s", absPath)
	}

	swaggerPath, err := exec.LookPath("swagger")
	if err != nil {
		gopath := os.Getenv("GOPATH")
		if gopath == "" {
			gopath = filepath.Join(os.Getenv("HOME"), "go")
		}
		swaggerPath = filepath.Join(gopath, "bin", "swagger")
		if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
			gobin := os.Getenv("GOBIN")
			if gobin != "" {
				swaggerPath = filepath.Join(gobin, "swagger")
				if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
					log.Fatal("go-swagger not found. Install with: go install github.com/go-swagger/go-swagger/cmd/swagger@latest")
				}
			} else {
				log.Fatal("go-swagger not found. Install with: go install github.com/go-swagger/go-swagger/cmd/swagger@latest")
			}
		}
	}

	cmd := exec.Command(swaggerPath, "generate", "client",
		"-f", absPath,
		"-t", ".",
		"-A", "bank-bug-api",
		"--client-package", "apiclient",
		"--model-package", "models",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to generate client: %v", err)
	}

	log.Println("Client generated successfully")
}
