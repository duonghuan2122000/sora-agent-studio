package events

import "testing"

func TestEventExample(t *testing.T) {
	if EventExample != "example:event" {
		t.Fatalf("EventExample = %q, want %q", EventExample, "example:event")
	}
}
