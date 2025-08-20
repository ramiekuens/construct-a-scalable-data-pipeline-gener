package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type GeneratePipelineRequest struct {
	Source      string `json:"source" validate:"required"`
	Destination string `json:"destination" validate:"required"`
	Schema      string `json:"schema" validate:"required"`
}

type GeneratePipelineResponse struct {
	PipelineID string `json:"pipeline_id"`
	Status     string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var validate *validator.Validate

func main() {
	validate = validator.New()

	http.HandleFunc("/generate-pipeline", generatePipelineHandler)
	http.ListenAndServe(":8080", nil)
}

func generatePipelineHandler(w http.ResponseWriter, r *http.Request) {
	var request GeneratePipelineRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = validate.Struct(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Generate pipeline logic goes here
	pipelineID := generatePipeline(request.Source, request.Destination, request.Schema)

	response := GeneratePipelineResponse{
		PipelineID: pipelineID,
		Status:     "success",
	}

	json.NewEncoder(w).Encode(response)
}

func generatePipeline(source, destination, schema string) string {
	// TO DO: Implement pipeline generation logic
	return "pipeline-id-123"
}