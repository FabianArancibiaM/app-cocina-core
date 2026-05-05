package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/fabian/platillo/internal/config"
)

const anthropicURL = "https://api.anthropic.com/v1/messages"
const anthropicVersion = "2023-06-01"

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type claudeResponse struct {
	Content []claudeContent `json:"content"`
}

type ClaudeService struct{}

func NewClaudeService() *ClaudeService {
	return &ClaudeService{}
}

// AutoTagPlato recibe nombre, ingredientes y pasos, y retorna una lista de tags sugeridos
// como vegano, sin gluten, vegetariano, rápido, económico, etc.
func (s *ClaudeService) AutoTagPlato(nombre string, ingredientes []string, pasos string) ([]string, error) {
	prompt := fmt.Sprintf(`Eres un asistente de cocina. Analiza este plato y devuelve ÚNICAMENTE un array JSON de strings con los tags que aplican.

Tags posibles: Vegano, Vegetariano, Sin gluten, Sin lactosa, Económico, Rápido (≤20 min), Fácil, Alto en proteína, Sin mariscos.

Plato: %s
Ingredientes: %s
Preparación: %s

Responde SOLO con el array JSON, sin explicación. Ejemplo: ["Vegano","Sin gluten","Rápido"]`,
		nombre,
		strings.Join(ingredientes, ", "),
		pasos,
	)

	reqBody := claudeRequest{
		Model:     "claude-haiku-4-5-20251001",
		MaxTokens: 200,
		Messages:  []claudeMessage{{Role: "user", Content: prompt}},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", anthropicURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", config.App.AnthropicAPIKey)
	req.Header.Set("anthropic-version", anthropicVersion)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("claude API error %d: %s", resp.StatusCode, string(raw))
	}

	var cr claudeResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return nil, err
	}

	if len(cr.Content) == 0 {
		return []string{}, nil
	}

	var tags []string
	if err := json.Unmarshal([]byte(cr.Content[0].Text), &tags); err != nil {
		// Si el modelo devuelve algo inesperado, retornamos vacío en vez de error
		return []string{}, nil
	}

	return tags, nil
}
