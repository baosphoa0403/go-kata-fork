package mockservice

import (
	"context"
	"fmt"
	"time"

	"github.com/medunes/go-kata/01-context-cancellation-concurrency/01-concurrent-aggregator/order"
	"github.com/medunes/go-kata/01-context-cancellation-concurrency/01-concurrent-aggregator/profile"
)

type ProfileServiceMock struct {
	SimulatedDuration time.Duration
	SimulateError     bool
	SimulatedProfiles []*profile.Profile
}

type OrderServiceMock struct {
	SimulatedDuration time.Duration
	SimulateError     bool
	SimulatedOrders   []*order.Order
}

func (ps *ProfileServiceMock) Get(ctx context.Context, id int) (*profile.Profile, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(ps.SimulatedDuration):
		if ps.SimulateError {
			return nil, fmt.Errorf("simulated profile search error")
		}
	}
	for _, p := range ps.SimulatedProfiles {
		if p.Id == id {
			return p, nil
		}
	}
	return nil, nil
}

func (os *OrderServiceMock) GetAll(ctx context.Context, userId int) ([]*order.Order, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(os.SimulatedDuration):
		if os.SimulateError {
			return nil, fmt.Errorf("simulated orders search error")
		}
		return os.SimulatedOrders, nil
	}
}
