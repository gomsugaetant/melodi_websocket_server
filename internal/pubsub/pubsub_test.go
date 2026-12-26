package pubsub_test

import (
	"context"
	"testing"

	"melodi_websocket/internal/pubsub"
)

func TestLocalPubSub(t *testing.T) {
	ps := pubsub.NewLocalPubSub()
	if ps.Name() != "autonome" {
		t.Fatalf("expected name autonome, got %s", ps.Name())
	}

	ok, _ := ps.CheckConnection(context.Background())
	if !ok {
		t.Fatal("expected local pubsub CheckConnection to succeed")
	}

	received := 0
	err := ps.Start(context.Background(), func(env pubsub.Envelope) int {
		received++
		return 3
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	count, err := ps.Publish(context.Background(), pubsub.Envelope{
		OriginNode: "node_1",
		Message:    map[string]any{"event": "ping"},
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}
	if count != 3 || received != 1 {
		t.Errorf("expected count=3 received=1, got count=%d received=%d", count, received)
	}

	if err := ps.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
}
