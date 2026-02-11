package versioncheck

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestCheckAndNotifyIsNoOp(_ *testing.T) {
	// Should not panic
	CheckAndNotify(nil, "")
	CheckAndNotify(&cobra.Command{Use: "test"}, "1.0.0")
}
