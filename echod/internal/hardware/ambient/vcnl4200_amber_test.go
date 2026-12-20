//go:build !dot

package ambient

import "testing"

// A count is the kernel driver's 0.024 lux at 50 ms: 841 counts read 20.2 lux on a unit.
func TestTheSmartDisplayCountsAsTheThinkSmartsDriverDoes(t *testing.T) {
	if got := vcnlLux(841); got < 20.18 || got > 20.19 {
		t.Errorf("841 counts read %.3f lux, want 20.184", got)
	}
}
