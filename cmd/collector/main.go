package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"equipmentstats/internal/application"
	"equipmentstats/internal/domain"
)

type insertResult struct {
	equipment string
	stats     []domain.InsertedStat
	err       error
}

func main() {
	ctx := context.Background()

	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)
	log.Println("[DEBUG] main: starting collector")

	resultsCh := make(chan insertResult, 3)
	wg := sync.WaitGroup{}
	wg.Add(3)

	log.Printf("[DEBUG] launching worker: %s", "CPE")
	go executeAndTrack(ctx, "CPE", application.CPEStatistics, resultsCh, &wg)

	log.Printf("[DEBUG] launching worker: %s", "STB")
	go executeAndTrack(ctx, "STB", application.STBStatistics, resultsCh, &wg)

	log.Printf("[DEBUG] launching worker: %s", "ONU")
	go executeAndTrack(ctx, "ONU", application.ONUStatistics, resultsCh, &wg)

	go func() {
		wg.Wait()
		log.Println("[DEBUG] waitgroup finished; closing resultsCh")
		close(resultsCh)
	}()

	for result := range resultsCh {
		log.Printf("[DEBUG] main: received result for %s", result.equipment)
		if result.err != nil {
			log.Printf("[ERROR] %s failed: %v", result.equipment, result.err)
			continue
		}
		for _, stat := range result.stats {
			fmt.Printf("[%s] | MODEL: %s inserted | ID: %d\n",
				result.equipment, stat.ModelName, stat.ModelID)
		}
	}

	fmt.Println("✅ Stats inserted successfully. Tracking finished.")
}

func executeAndTrack(
	ctx context.Context,
	equipment string,
	fn func(context.Context) ([]domain.InsertedStat, error),
	out chan<- insertResult,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	log.Printf("[DEBUG] %s: executeAndTrack started", equipment)
	// opcionalmente proteger contra panic
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[PANIC] %s: recovered panic: %v", equipment, r)
			out <- insertResult{equipment: equipment, stats: nil, err: fmt.Errorf("panic: %v", r)}
		}
	}()

	stats, err := fn(ctx)
	if err != nil {
		log.Printf("[ERROR] %s: function returned error: %v", equipment, err)
	} else {
		log.Printf("[DEBUG] %s: function returned %d ids", equipment, len(stats))
	}
	out <- insertResult{equipment: equipment, stats: stats, err: err}
}
