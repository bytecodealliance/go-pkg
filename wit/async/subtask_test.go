package async

import "testing"

func TestUnpackSubtaskStatus(t *testing.T) {
	cases := []struct {
		name        string
		packed      uint32
		wantSubtask uint32
		wantState   uint32
	}{
		{"zero", 0, 0, STATUS_STARTING},
		{"returned, no subtask allocated", STATUS_RETURNED, 0, STATUS_RETURNED},
		{"started with a real handle", (7 << 4) | STATUS_STARTED, 7, STATUS_STARTED},
		{"starting with a real handle", (3 << 4) | STATUS_STARTING, 3, STATUS_STARTING},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			subtask, state := unpackSubtaskStatus(c.packed)
			if subtask != c.wantSubtask || state != c.wantState {
				t.Fatalf("unpackSubtaskStatus(%#x) = (%d, %d), want (%d, %d)", c.packed, subtask, state, c.wantSubtask, c.wantState)
			}
		})
	}
}

// TestSubtaskNeedsDrop is the regression test for the bug this package
// shipped between #21 landing and this fix: SubtaskWait's STATUS_RETURNED
// case must not try to drop a subtask handle of 0, since a synchronous
// return packs one when none was ever allocated, and dropping handle 0
// traps the whole component with "unknown handle index 0".
func TestSubtaskNeedsDrop(t *testing.T) {
	if subtaskNeedsDrop(0) {
		t.Fatal("subtask 0 means no subtask was allocated and must never be dropped")
	}
	for _, handle := range []uint32{1, 2, 7, 0xFFFF} {
		if !subtaskNeedsDrop(handle) {
			t.Fatalf("a real subtask handle (%d) must be dropped", handle)
		}
	}
}
