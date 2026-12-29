// Package evqueue is the event queue that the platforms share.
package evqueue

import "github.com/bankai-tensei/gowaku/platform"

// Queue is a FIFO that reuses its storage, so that steady-state event
// delivery does not allocate.
type Queue struct {
	events []platform.Event
	head   int
}

// Push appends ev. A redraw, resize or pointer move replaces an identical-kind
// event for the same window at the tail: a drag produces far more of them than
// can be drawn, and only the latest matters. A resize also takes out the
// resizes and redraws of its window that wait before it; see dropStale.
func (q *Queue) Push(ev platform.Event) {
	switch ev.Kind {
	case platform.EventResize:
		q.dropStale(ev.Window)
	case platform.EventRedraw, platform.EventPointerMove:
		if n := len(q.events); n > q.head {
			last := &q.events[n-1]
			if last.Kind == ev.Kind && last.Window == ev.Window {
				*last = ev
				return
			}
		}
	}
	q.events = append(q.events, ev)
}

// dropStale takes out the resizes and redraws of window that a new resize of
// it makes stale. The window has left the size of the resizes, and the new one
// draws a whole frame, so handling them would only draw frames that nobody
// sees: X11 sends an Expose after each ConfigureNotify of a drag, and a window
// that drew them all would trail the pointer.
//
// It looks back past the events of other windows and those of none, which do
// not depend on the size of this one, and stops at any other event of the
// window, so that input keeps its place among the sizes it was made at.
func (q *Queue) dropStale(window platform.WindowID) {
	// kept is where the events that stay end up, from the tail down.
	kept := len(q.events)
	i := kept - 1
	for ; i >= q.head; i-- {
		ev := &q.events[i]
		if ev.Window == window {
			if ev.Kind != platform.EventResize && ev.Kind != platform.EventRedraw {
				break
			}
			continue
		}
		kept--
		if kept != i {
			q.events[kept] = *ev
		}
	}
	// The events up to i stay in front of those moved to the tail.
	n := i + 1 + copy(q.events[i+1:], q.events[kept:])
	clear(q.events[n:])
	q.events = q.events[:n]
}

// Pop removes the oldest event and reports whether there was one.
func (q *Queue) Pop() (platform.Event, bool) {
	if q.head == len(q.events) {
		return platform.Event{}, false
	}
	ev := q.events[q.head]
	q.head++
	if q.head == len(q.events) {
		q.events = q.events[:0]
		q.head = 0
	}
	return ev, true
}
