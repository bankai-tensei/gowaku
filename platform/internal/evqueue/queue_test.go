package evqueue

import (
	"fmt"
	"slices"
	"testing"

	"github.com/bankai-tensei/gowaku/platform"
)

func TestEventQueue_FIFO(t *testing.T) {
	var q Queue
	q.Push(platform.Event{Kind: platform.EventClose, Window: 1})
	q.Push(platform.Event{Kind: platform.EventWake})
	for _, want := range []platform.EventKind{platform.EventClose, platform.EventWake} {
		ev, ok := q.Pop()
		if !ok || ev.Kind != want {
			t.Fatalf("got %v %v, want %v", ev.Kind, ok, want)
		}
	}
	if _, ok := q.Pop(); ok {
		t.Error("queue must be empty")
	}
}

func TestEventQueue_MergesConsecutiveResizeOfSameWindow(t *testing.T) {
	var q Queue
	q.Push(platform.Event{Kind: platform.EventResize, Window: 1, PhysicalWidth: 10})
	q.Push(platform.Event{Kind: platform.EventResize, Window: 1, PhysicalWidth: 20})
	ev, _ := q.Pop()
	if ev.PhysicalWidth != 20 {
		t.Errorf("got width %d, want the latest 20", ev.PhysicalWidth)
	}
	if _, ok := q.Pop(); ok {
		t.Error("the two resizes must have merged")
	}
}

func resize(window platform.WindowID, width int) platform.Event {
	return platform.Event{Kind: platform.EventResize, Window: window, PhysicalWidth: width}
}

func redraw(window platform.WindowID) platform.Event {
	return platform.Event{Kind: platform.EventRedraw, Window: window}
}

// drain pops every event and names it: its kind, its window, and its width for
// a resize.
func drain(q *Queue) []string {
	var got []string
	for {
		ev, ok := q.Pop()
		if !ok {
			return got
		}
		s := fmt.Sprintf("%v %d", ev.Kind, ev.Window)
		if ev.Kind == platform.EventResize {
			s += fmt.Sprintf(" %d", ev.PhysicalWidth)
		}
		got = append(got, s)
	}
}

func TestEventQueue_ResizeTakesOutTheStaleOnes(t *testing.T) {
	key := platform.Event{Kind: platform.EventKeyDown, Window: 1}
	wake := platform.Event{Kind: platform.EventWake}
	tests := []struct {
		name   string
		events []platform.Event
		want   []string
	}{
		{
			// X11 sends an Expose after each ConfigureNotify of a drag.
			"a drag with a redraw after each resize",
			[]platform.Event{resize(1, 10), redraw(1), resize(1, 20), redraw(1), resize(1, 30), redraw(1)},
			[]string{"resize 1 30", "redraw 1"},
		},
		{
			"input keeps its place between the sizes",
			[]platform.Event{resize(1, 10), key, redraw(1), resize(1, 20)},
			[]string{"resize 1 10", "key-down 1", "resize 1 20"},
		},
		{
			"other windows and wakes stay, in order",
			[]platform.Event{key, resize(1, 10), resize(2, 11), wake, redraw(1), redraw(2), resize(1, 20)},
			[]string{"key-down 1", "resize 2 11", "wake 0", "redraw 2", "resize 1 20"},
		},
		{
			"only redraws before it",
			[]platform.Event{redraw(1), wake, redraw(1), resize(1, 20)},
			[]string{"wake 0", "resize 1 20"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q Queue
			for _, ev := range tt.events {
				q.Push(ev)
			}
			if got := drain(&q); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEventQueue_ResizeLeavesConsumedEventsAlone(t *testing.T) {
	var q Queue
	for _, ev := range []platform.Event{resize(1, 10), redraw(2), redraw(1)} {
		q.Push(ev)
	}
	q.Pop()
	q.Push(resize(1, 20))
	if got, want := drain(&q), []string{"redraw 2", "resize 1 20"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEventQueue_KeepsResizeOfDifferentWindows(t *testing.T) {
	var q Queue
	q.Push(platform.Event{Kind: platform.EventResize, Window: 1})
	q.Push(platform.Event{Kind: platform.EventResize, Window: 2})
	q.Pop()
	if _, ok := q.Pop(); !ok {
		t.Error("resize of another window must not merge")
	}
}

func TestEventQueue_NeverMergesClose(t *testing.T) {
	var q Queue
	q.Push(platform.Event{Kind: platform.EventClose, Window: 1})
	q.Push(platform.Event{Kind: platform.EventClose, Window: 1})
	q.Pop()
	if _, ok := q.Pop(); !ok {
		t.Error("close must not merge")
	}
}

func TestEventQueue_DoesNotMergeWithConsumedEvent(t *testing.T) {
	var q Queue
	q.Push(platform.Event{Kind: platform.EventResize, Window: 1, PhysicalWidth: 1})
	q.Push(platform.Event{Kind: platform.EventWake})
	q.Pop()
	q.Pop()
	q.Push(platform.Event{Kind: platform.EventResize, Window: 1, PhysicalWidth: 2})
	if ev, ok := q.Pop(); !ok || ev.PhysicalWidth != 2 {
		t.Errorf("got %v %v, want the new resize", ev, ok)
	}
}

func TestEventQueue_SteadyStateDoesNotAllocate(t *testing.T) {
	var q Queue
	q.Push(platform.Event{Kind: platform.EventWake})
	q.Pop()
	allocs := testing.AllocsPerRun(100, func() {
		q.Push(platform.Event{Kind: platform.EventRedraw, Window: 1})
		q.Push(platform.Event{Kind: platform.EventResize, Window: 1})
		q.Pop()
	})
	if allocs != 0 {
		t.Errorf("got %v allocs, want 0", allocs)
	}
}
