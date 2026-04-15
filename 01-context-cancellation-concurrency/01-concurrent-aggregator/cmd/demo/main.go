package main

import (
	"context"
	"fmt"
	"log"
	"time"

	concurrentaggregator "github.com/medunes/go-kata/01-context-cancellation-concurrency/01-concurrent-aggregator"
	mockservice "github.com/medunes/go-kata/01-context-cancellation-concurrency/01-concurrent-aggregator/mock-service"
	"github.com/medunes/go-kata/01-context-cancellation-concurrency/01-concurrent-aggregator/order"
	"github.com/medunes/go-kata/01-context-cancellation-concurrency/01-concurrent-aggregator/profile"
)

func main() {
	ua := concurrentaggregator.NewUserAggregator(
		&mockservice.OrderServiceMock{
			SimulatedDuration: 10 * time.Millisecond,
			SimulateError:     false,
			SimulatedOrders:   []*order.Order{{Id: 1, UserId: 1, Cost: 100.0}},
		},
		&mockservice.ProfileServiceMock{
			SimulatedDuration: 10 * time.Millisecond,
			SimulateError:     false,
			SimulatedProfiles: []*profile.Profile{{Id: 1, Name: "Alice"}},
		},
	)

	aggregatedProfiles, err := ua.Aggregate(context.Background(), 1)
	if err != nil {
		log.Fatalf("failed to aggregate: %v", err)
	}

	for _, p := range aggregatedProfiles {
		fmt.Println(p.Name, p.Cost)
	}
}
