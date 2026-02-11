package telemetry

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestTrackCommandDetachedIsNoOp(_ *testing.T) {
	// Should not panic
	TrackCommandDetached(nil, "", "", false, "")
	TrackCommandDetached(&cobra.Command{Use: "test"}, "manual-commit", "claude-code", true, "1.0.0")
}

func TestSendEventIsNoOp(_ *testing.T) {
	// Should not panic
	SendEvent("")
	SendEvent("anything")
}
