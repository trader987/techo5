package media

import "sync/atomic"

// NamedSkipper takes next and previous for a track a program on the device started with a title of its
// own and a queue of its own (an add-on's media.play with skip: feature/addonhost). Reaches is whether
// the track started with t is such a one; Skip passes the press on. Both are called with no lock held
// and must not block.
type NamedSkipper interface {
	Reaches(t *Title) bool
	Skip(t *Title, how Transport)
}

var namedSkipper atomic.Pointer[NamedSkipper]

// SetNamedSkipper hands the player the program that takes skips for its tracks.
func SetNamedSkipper(n NamedSkipper) { namedSkipper.Store(&n) }

// namedSkips is the skipper the loaded track's skips go to, nil when it has none.
func (p *Player) namedSkips() (NamedSkipper, *Title) {
	n := namedSkipper.Load()
	if n == nil {
		return nil, nil
	}
	t := p.stream.Title()
	if t == nil || !(*n).Reaches(t) {
		return nil, nil
	}
	return *n, t
}
