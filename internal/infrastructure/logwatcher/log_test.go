package logwatcher

import "testing"

func TestNop(t *testing.T) {
	Nop("ignored %d", 1)
}
