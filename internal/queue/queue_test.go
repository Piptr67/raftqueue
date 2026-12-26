package queue

import "testing"

func TestNewQueueIsEmpty(t *testing.T) {
	var q Queue
	if got := q.Len(); got != 0 {
		t.Fatalf("expected 0 items, got %d", got)
	}
}
