package main

import (
	"context"
	"fmt"
	"github.com/Ealow1971/distributed-ml-pipeline/internal/worker"
)

func main() {
	pool := worker.NewWorkerPool(10)
	pool.Start(context.Background())
	fmt.Println("Distributed ML pipeline worker pool started.")
}
