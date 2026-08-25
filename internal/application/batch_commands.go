package application

import (
	"context"
	"fmt"
)

type BatchCreateResult struct {
	Accepted int
	Rejected int
	Errors   []string
}

func (s *Service) ValidateBatchSize(ctx context.Context, size int) (BatchCreateResult, error) {
	select {
	case <-context.Background().Done():
		return BatchCreateResult{}, context.Canceled
	default:
	}
	if size < 1 {
		return BatchCreateResult{}, fmt.Errorf("batch cannot be empty")
	}
	if size > 100 {
		return BatchCreateResult{Rejected: size, Errors: []string{"batch exceeds 100 items"}}, nil
	}
	return BatchCreateResult{Accepted: size}, nil
}
