package async

// unpackSubtaskStatus splits an async-lowered call's packed return value
// into its subtask handle and call-state, per the canonical ABI's
// `packed := subtask<<4 | state` encoding.
func unpackSubtaskStatus(packed uint32) (subtask uint32, state uint32) {
	return packed >> 4, packed & 0xF
}

// subtaskNeedsDrop reports whether a subtask handle unpacked from a
// STATUS_RETURNED result needs releasing via subtaskDrop.
//
// STATUS_RETURNED means the call completed before the caller ever got a
// chance to wait on it, which means no subtask was allocated for it at
// all - subtask packs as 0 in that case, not a real handle. Dropping
// handle 0 traps with "unknown handle index 0"; this was found by
// running a real guest-to-guest async call across a wac-composed WASI
// component and watching the very first one trap.
func subtaskNeedsDrop(subtask uint32) bool {
	return subtask != 0
}
