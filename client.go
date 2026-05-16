package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	serverURL    = "http://localhost:8080/cotacao"
	clientTimeout = 300 * time.Millisecond
	outputFile   = "cotacao.txt"
)

type cotacaoResponse struct {
	Bid string `json:"bid"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), clientTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, serverURL, nil)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("timeout exceeded: requisição ao servidor")
		}
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("servidor retornou status %d: %s", resp.StatusCode, body)
	}

	var cotacao cotacaoResponse
	if err := json.Unmarshal(body, &cotacao); err != nil {
		log.Fatal(err)
	}

	content := fmt.Sprintf("Dólar: %s", cotacao.Bid)
	if err := os.WriteFile(outputFile, []byte(content), 0644); err != nil {
		log.Fatal(err)
	}

	log.Printf("cotação salva em %s", outputFile)
}
