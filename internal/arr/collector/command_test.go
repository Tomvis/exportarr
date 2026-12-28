package collector

import "testing"

func TestCommandCollect(t *testing.T) {
	runSharedCollectorTest(t, "command", "expected_command_metrics.txt", NewCommandCollector)
}

func TestCommandCollect_FailureDoesntPanic(t *testing.T) {
	runFailureTest(t, NewCommandCollector)
}
