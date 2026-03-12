package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-stress-test/internal/stress"
)

const (
	defaultTimeoutSeconds = 30
)

func main() {
	var (
		url         string
		requests    int
		concurrency int
		timeoutSec  int
	)

	flag.StringVar(&url, "url", "", "URL do serviço a ser testado (obrigatório)")
	flag.IntVar(&requests, "requests", 0, "Número total de requisições a serem realizadas (obrigatório)")
	flag.IntVar(&concurrency, "concurrency", 0, "Número de chamadas simultâneas (obrigatório)")
	flag.IntVar(&timeoutSec, "timeout", defaultTimeoutSeconds, "Timeout em segundos para cada requisição HTTP")

	flag.Parse()

	if err := run(url, requests, concurrency, timeoutSec); err != nil {
		log.Printf("erro: %v", err)
		os.Exit(1)
	}
}

func run(url string, requests, concurrency, timeoutSec int) error {
	if url == "" {
		return fmt.Errorf("parâmetro --url é obrigatório")
	}

	if requests <= 0 {
		return fmt.Errorf("parâmetro --requests deve ser maior que zero")
	}

	if concurrency <= 0 {
		return fmt.Errorf("parâmetro --concurrency deve ser maior que zero")
	}

	if concurrency > requests {
		concurrency = requests
	}

	cfg := stress.Config{
		URL:         url,
		Requests:    requests,
		Concurrency: concurrency,
		Timeout:     time.Duration(timeoutSec) * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	go func() {
		<-sigCh
		log.Println("sinal recebido, cancelando execução...")
		cancel()
	}()

	runner := stress.NewRunner(cfg)

	result, err := runner.Run(ctx)
	if err != nil {
		return err
	}

	printReport(result)

	return nil
}

func printReport(result stress.Result) {
	fmt.Println("========== Relatório de Teste de Carga ==========")
	fmt.Printf("URL: %s\n", result.Config.URL)
	fmt.Printf("Total de requisições planejadas: %d\n", result.Config.Requests)
	fmt.Printf("Concorrência: %d\n", result.Config.Concurrency)
	fmt.Println("-------------------------------------------------")
	fmt.Printf("Tempo total: %v\n", result.TotalDuration)
	fmt.Printf("Total de requisições executadas: %d\n", result.TotalRequests)
	fmt.Printf("Respostas HTTP 200: %d\n", result.SuccessCount)
	fmt.Println("Distribuição de status HTTP:")
	for code, count := range result.StatusCodeCounts {
		fmt.Printf("  %d: %d\n", code, count)
	}
	if result.ErrorCount > 0 {
		fmt.Printf("Total de erros (requisições sem resposta HTTP válida): %d\n", result.ErrorCount)
	}
	fmt.Println("=================================================")
}

