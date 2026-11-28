package input

import (
	"testing"
	"time"
)

func TestHoldWindow(t *testing.T) {
	var tr Tracker
	t0 := time.Unix(0, 0)
	tr.Press(Left, t0)
	if !tr.State(t0).Left || !tr.State(t0.Add(HoldWindow-1)).Left {
		t.Fatal("left should be held inside the window")
	}
	if tr.State(t0.Add(HoldWindow)).Left {
		t.Fatal("left should be released after the window")
	}
	tr.Press(Left, t0.Add(HoldWindow-1)) // auto-repeat extends the hold
	if !tr.State(t0.Add(HoldWindow + 10)).Left {
		t.Fatal("repeat should extend the hold")
	}
}

func TestOppositeDirectionCancels(t *testing.T) {
	var tr Tracker
	now := time.Unix(0, 0)
	tr.Press(Left, now)
	tr.Press(Right, now)
	st := tr.State(now)
	if st.Left || !st.Right {
		t.Fatalf("state %+v", st)
	}
	tr.Press(Left, now)
	if st = tr.State(now); !st.Left || st.Right {
		t.Fatalf("state %+v", st)
	}
}

func TestFireResetAndInvalidKey(t *testing.T) {
	var tr Tracker
	now := time.Unix(0, 0)
	tr.Press(Fire, now)
	tr.Press(Key(99), now) // ignored
	if !tr.State(now).Fire {
		t.Fatal("fire should be held")
	}
	tr.Reset()
	if tr.State(now).Fire {
		t.Fatal("reset should release")
	}
}

func TestExactModeIgnoresTimedPresses(t *testing.T) {
	var tr Tracker
	now := time.Unix(0, 0)
	tr.Raw(Left, true, now)
	if !tr.Exact() {
		t.Fatal("raw event should switch to exact mode")
	}
	// Held far longer than the timed window, no repeat events needed.
	if !tr.State(now.Add(time.Second)).Left {
		t.Fatal("exact hold must not expire with the timed window")
	}
	tr.Raw(Left, false, now.Add(time.Second))
	if tr.State(now.Add(time.Second)).Left {
		t.Fatal("release must stop movement immediately")
	}
	tr.Press(Right, now.Add(2*time.Second)) // timed presses are ignored now
	if tr.State(now.Add(2 * time.Second)).Right {
		t.Fatal("timed press must be ignored in exact mode")
	}
}

func TestExactModeConflictsAndWatchdog(t *testing.T) {
	var tr Tracker
	t0 := time.Unix(0, 0)
	tr.Raw(Left, true, t0)
	tr.Raw(Right, true, t0.Add(100*time.Millisecond))
	st := tr.State(t0.Add(200 * time.Millisecond))
	if st.Left || !st.Right {
		t.Fatalf("most recent direction should win: %+v", st)
	}
	tr.Raw(Left, true, t0.Add(300*time.Millisecond)) // auto-repeat of Left must not steal priority
	if st = tr.State(t0.Add(300 * time.Millisecond)); st.Left || !st.Right {
		t.Fatalf("repeat changed priority: %+v", st)
	}
	tr.Raw(Right, false, t0.Add(400*time.Millisecond))
	if st = tr.State(t0.Add(400 * time.Millisecond)); !st.Left || st.Right {
		t.Fatalf("left should resume after right is released: %+v", st)
	}
	// A key that never reports its release stops after the watchdog time.
	if tr.State(t0.Add(300*time.Millisecond + Watchdog)).Left {
		t.Fatal("watchdog should release a stuck key")
	}
	tr.Raw(Key(99), true, t0) // ignored
	tr.Reset()
	if !tr.Exact() {
		t.Fatal("reset must keep exact mode")
	}
}

func TestExactFire(t *testing.T) {
	var tr Tracker
	now := time.Unix(0, 0)
	tr.Raw(Fire, true, now)
	if !tr.State(now).Fire {
		t.Fatal("fire should be held")
	}
	tr.Raw(Fire, false, now)
	if tr.State(now).Fire {
		t.Fatal("fire should be released")
	}
}
