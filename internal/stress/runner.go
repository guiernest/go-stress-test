package stress

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// Runner executa o teste de carga com base na configuração informada.
type Runner struct {
	config Config
	client *http.Client
}

// NewRunner cria uma nova instância de Runner com client HTTP configurado.
func NewRunner(cfg Config) *Runner {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   cfg.Timeout,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          cfg.Concurrency * 2,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	client := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
	}

	return &Runner{
		config: cfg,
		client: client,
	}
}

// Run executa o teste de carga até completar o número de requisições.
func (r *Runner) Run(ctx context.Context) (Result, error) {
	start := time.Now()

	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		statusCount = make(map[int]int)
		successes   int
		errors      int
	)

	requestsCh := make(chan struct{})

	worker := func() {
		defer wg.Done()

		for range requestsCh {
			select {
			case <-ctx.Done():
				return
			default:
			}

			statusCode, err := r.doRequest(ctx)
			mu.Lock()
			if err != nil {
				errors++
			} else {
				if statusCode == http.StatusOK {
					successes++
				}
				statusCount[statusCode]++
			}
			mu.Unlock()
		}
	}

	wg.Add(r.config.Concurrency)
	for i := 0; i < r.config.Concurrency; i++ {
		go worker()
	}

	go func() {
		defer close(requestsCh)
		for i := 0; i < r.config.Requests; i++ {
			select {
			case <-ctx.Done():
				return
			case requestsCh <- struct{}{}:
			}
		}
	}()

	wg.Wait()

	if ctx.Err() != nil && errors == 0 && successes == 0 {
		return Result{}, fmt.Errorf("execução cancelada: %w", ctx.Err())
	}

	totalDuration := time.Since(start)

	totalRequests := successes + errors

	return Result{
		Config:           r.config,
		TotalDuration:    totalDuration,
		TotalRequests:    totalRequests,
		SuccessCount:     successes,
		ErrorCount:       errors,
		StatusCodeCounts: statusCount,
	}, nil
}

func (r *Runner) doRequest(ctx context.Context) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.config.URL, nil)
	if err != nil {
		return 0, err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

