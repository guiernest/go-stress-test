package stress

import "time"

// Config representa a configuração de um teste de carga.
type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Timeout     time.Duration
}

