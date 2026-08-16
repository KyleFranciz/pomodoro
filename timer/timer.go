// Package timer - helps w/ setting up the base functionality
package timer

import "time"

// Mode - new type
type Mode int

// for making enums - switching between modes
const (
	Work Mode = iota
	Break
)

// Timer - struct to be able to help with handling time
type Timer struct {
	Remaining     time.Duration // time remaining for the timer running
	Mode          Mode          // work or break
	Running       bool          // is the timer currently running
	WorkDuration  time.Duration // duration on the work timer
	BreakDuration time.Duration // duration on the break timer
}

// Tick method to help w/ updating the timer
func (t Timer) Tick() Timer {
	// if timer is paused and not running
	if !t.Running {
		return t // return current timer
	}

	// decrement the time in seconds
	t.Remaining -= time.Second

	// if timer hits 0 trigger switching mode
	if t.Remaining <= 0 {
		// if the current mode is work
		if t.Mode == Work {
			// switch to break
			t.Mode = Break
			t.Remaining = t.BreakDuration // set time duration to breakDuration
		} else {
			// switch to back to work
			t.Mode = Work
			t.Remaining = t.WorkDuration // set timer remaining to workDuration
		}
	}

	return t
}

func (t Timer) Progress() float64 {
	total := t.WorkDuration
	// switch timer duration when mode changes
	if t.Mode == Break {
		total = t.BreakDuration
	}

	if total <= 0 {
		return 0
	}

	// auto ajust the progress amount
	progress := 1 - float64(t.Remaining)/float64(total)

	if progress < 0 {
		return 0
	}
	if progress > 1 {
		return 1
	}

	return progress
}

// New - constructor to make a new timer instance
func New(work, brk time.Duration) Timer {
	return Timer{
		Remaining:     work,
		Mode:          Work,
		Running:       true,
		WorkDuration:  work,
		BreakDuration: brk,
	}
}
