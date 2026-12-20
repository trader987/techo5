//go:build dot || spot || panel

package layout

import "errors"

// Sparrow is whether this is the Lenovo Smart Clock, which runs only the Show build (sparrow_screen.go).
func Sparrow() bool { return false }

// Ivy is whether this is the Lenovo Smart Display 7, which runs only the Show build (ivy.go).
func Ivy() bool { return false }

// Amber is whether this is the Lenovo Smart Display 8, which runs only the Show build (amber.go).
func Amber() bool { return false }

// AmberMainline is never true outside the Show build.
func AmberMainline() bool { return false }

// Amber49 is never true outside the Show build.
func Amber49() bool { return false }

// AmberGPIO reads nothing outside the Show build: there is no Smart Display there.
func AmberGPIO(int) (bool, error) { return false, errNotAmber }

var errNotAmber = errors.New("layout: not a Smart Display")
