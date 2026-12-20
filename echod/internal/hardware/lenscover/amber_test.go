//go:build !dot && !spot

package lenscover

import (
	"errors"
	"testing"
)

// The display's slider reads 1 open and 0 across the lens, and a pin that cannot be read is no reading.
func TestTheSmartDisplay8SliderIsReadFromItsPin(t *testing.T) {
	defer func(f func() (bool, error)) { amberPin = f }(amberPin)
	var open bool
	var fail error
	amberPin = func() (bool, error) { return open, fail }
	for _, open = range []bool{true, false} {
		if covered, err := amberCovered(); err != nil || covered == open {
			t.Errorf("open %v read covered=%v err=%v", open, covered, err)
		}
	}
	fail = errors.New("no pin")
	if _, err := amberCovered(); !errors.Is(err, fail) {
		t.Errorf("an unreadable pin gave %v", err)
	}
}
