package domain

// PhotoFilters are the looks a picture can get. The names are fixed; what they
// do is in the photos adapter, and for the preview in the client.
var PhotoFilters = []string{"none", "mono", "warm", "cool", "bright", "faded"}

// PhotoEdit changes a picture: first the turn, then the crop, then the filter.
type PhotoEdit struct {
	// Turns are quarter turns to the right.
	Turns int
	// The part to keep, as shares of the turned picture, from 0 to 1.
	X, Y, Width, Height float64
	Filter              string
}

// Check validates the edit.
func (e PhotoEdit) Check() error {
	p := Problems{}
	if e.Turns < 0 || e.Turns > 3 {
		p.Add("turns", "Turn a picture up to three times.")
	}
	// A little room for rounding in the browser. NaN fails every comparison.
	const slack = 1e-6
	inside := e.X >= 0 && e.Y >= 0 && e.Width > 0 && e.Height > 0 && e.X+e.Width <= 1+slack && e.Y+e.Height <= 1+slack
	if !inside {
		p.Add("crop", "Choose a part inside the picture.")
	}
	known := false
	for _, f := range PhotoFilters {
		known = known || f == e.Filter
	}
	if !known {
		p.Add("filter", "Choose a filter from the list.")
	}
	return p.Err()
}
