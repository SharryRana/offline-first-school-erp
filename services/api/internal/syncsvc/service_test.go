package syncsvc

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPushOutboxEmptyResultUsesArrays(t *testing.T) {
	result, err := NewService(nil).PushOutbox(context.Background(), "", "", PushOutboxInput{})
	if err != nil {
		t.Fatal(err)
	}

	got, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"accepted_event_ids":[],"duplicate_event_ids":[],"rejected_event_ids":[]}`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
