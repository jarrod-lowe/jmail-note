package register

import (
	"reflect"
	"testing"

	"github.com/jarrod-lowe/jmail-core/typekit"
	"github.com/jarrod-lowe/jmail-core/typekit/fakecore"

	"github.com/jarrod-lowe/jmail-note/internal/note"
	"github.com/jarrod-lowe/jmail-note/rdk-managed/schedule"
)

func start(t *testing.T) (*Handler, *fakecore.Core) {
	t.Helper()
	core := fakecore.New(t)
	h, err := with(core.URL, core.Config())
	if err != nil {
		t.Fatal(err)
	}
	return h, core
}

func TestHourlyRegistersNotes(t *testing.T) {
	h, core := start(t)
	if core.Requests(typekit.CallRegister) != 0 {
		t.Error("it registered before a run, where a failure would be no failed run")
	}
	for range 2 {
		if err := h.Hourly(t.Context(), schedule.Run{}); err != nil {
			t.Fatal(err)
		}
	}
	want, err := note.Manifest()
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := core.Manifest(note.Type); !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("core has %+v", got)
	}
	if n := core.Requests(typekit.CallRegister); n != 2 {
		t.Errorf("core was asked %d times in two runs", n)
	}
}

// A run that fails is what makes AWS try again, and what sets off the alarm.
func TestHourlyFailsIfCoreDoesNotTakeIt(t *testing.T) {
	for name, statuses := range map[string][]int{"refused": {400}, "down": {500, 500, 500}} {
		t.Run(name, func(t *testing.T) {
			h, core := start(t)
			core.Fail(typekit.CallRegister, statuses...)
			if err := h.Hourly(t.Context(), schedule.Run{}); err == nil {
				t.Error("there is no error")
			}
			if err := h.Hourly(t.Context(), schedule.Run{}); err != nil {
				t.Errorf("the next run fails too: %v", err)
			}
		})
	}
}

func TestItNeedsCoresAddress(t *testing.T) {
	t.Setenv("CORE_URL", "")
	if _, err := New(t.Context()); err == nil {
		t.Error("there is no error")
	}
}
