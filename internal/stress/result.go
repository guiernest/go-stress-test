package stress

import (
	"time"
)

// Result agrega as métricas de um teste de carga.
type Result struct {
	Config           Config
	TotalDuration    time.Duration
	TotalRequests    int
	SuccessCount     int
	ErrorCount       int
	StatusCodeCounts map[int]int
}

