package list

import (
	"context"
)

type ListService interface {
	List(ctx context.Context) ([]string, error)
}
