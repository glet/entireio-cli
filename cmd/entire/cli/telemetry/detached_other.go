//go:build !unix

package telemetry

// spawnDetachedAnalytics is a no-op (telemetry disabled).
func spawnDetachedAnalytics(_ string) {}
