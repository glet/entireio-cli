package telemetry

import "github.com/spf13/cobra"

// Telemetry has been disabled in this fork.

// TrackCommandDetached is a no-op.
func TrackCommandDetached(_ *cobra.Command, _ string, _ string, _ bool, _ string) {
	// no-op
}

// SendEvent is a no-op.
func SendEvent(_ string) {
	// no-op
}
