//go:build tinygo

package async

import (
	"fmt"
	"runtime"
	"unsafe"
)

// This is the TinyGo implementation. Exports are stackful and every goroutine
// is a thread that blocks on its own waitable set. A thread that blocks in
// waitable-set.wait does not stop the other threads. There is no callback
// loop, no task state and no scheduler idle hook.

// DrainHook, if set, is called after the body of an export has returned its
// result. The export does not complete until it returns, so it can wait for
// work that the body started, such as a goroutine that writes a response
// body. If it is not set, Run waits until the goroutines that were started
// since it began have finished, which assumes that exports do not overlap.
var DrainHook func()

// Run runs the body of an async export on the calling thread. After the body
// has returned its result, it keeps the task alive until the work that the
// body started has finished, so a handler can stream a response body from a
// goroutine.
func Run(closure func()) uint32 {
	base := runtime.NumGoroutine()
	closure()
	if DrainHook != nil {
		DrainHook()
	} else {
		for runtime.NumGoroutine() > base {
			runtime.Gosched()
		}
	}
	return CALLBACK_CODE_EXIT
}

// Callback is not used. Exports are stackful and have no callback.
func Callback(event0, event1, event2 uint32) uint32 {
	panic("async: callback exports are not used")
}

// waitFor blocks the calling thread until the waitable has an event and
// returns the event and its payload.
func waitFor(handle uint32) (event, payload uint32) {
	set := waitableSetNew()
	waitableJoin(handle, set)
	var buf [2]uint32
	pinner := runtime.Pinner{}
	pinner.Pin(&buf)
	event = waitableSetWait(set, unsafe.Pointer(&buf[0]))
	pinner.Unpin()
	waitableJoin(handle, 0)
	waitableSetDrop(set)
	return event, buf[1]
}

func SubtaskWait(status uint32) {
	subtask := status >> 4
	status = status & 0xF

	switch status {
	case STATUS_STARTING, STATUS_STARTED:
		event, payload := waitFor(subtask)
		if event != EVENT_SUBTASK || payload != STATUS_RETURNED {
			panic(fmt.Sprintf("unexpected subtask event %v payload %v", event, payload))
		}
		subtaskDrop(subtask)

	case STATUS_RETURNED:
		// The call already finished by the time the async-lowered import
		// itself returned - no wait needed, but the subtask handle this
		// status is packed with (subtask := status >> 4) still exists and
		// still needs releasing, exactly like the STARTED path just above
		// does once its own wait resolves. Omitting this leaks one
		// subtask-table slot per synchronously-completing call - against
		// a fast local backend (nothing to actually wait on), calls
		// complete synchronously far more often than not, so this
		// accumulates quickly into host-side "cannot enter component
		// instance" failures under real load.
		subtaskDrop(subtask)

	default:
		panic(fmt.Sprintf("unexpected subtask status: %v", status))
	}
}

func FutureOrStreamWait(code uint32, handle int32) (uint32, uint32) {
	if code == RETURN_CODE_BLOCKED {
		_, code = waitFor(uint32(handle))
	}

	count := code >> 4
	code = code & 0xF

	return code, count
}

func Yield() {
	runtime.Gosched()
}

//go:wasmimport $root [waitable-set-new]
//go:noescape
func waitableSetNew() uint32

//go:wasmimport $root [waitable-set-wait]
//go:noescape
func waitableSetWait(waitableSet uint32, eventPayload unsafe.Pointer) uint32

//go:wasmimport $root [waitable-set-drop]
//go:noescape
func waitableSetDrop(waitableSet uint32)

//go:wasmimport $root [waitable-join]
//go:noescape
func waitableJoin(waitable, waitableSet uint32)

//go:wasmimport $root [subtask-drop]
//go:noescape
func subtaskDrop(subtask uint32)
