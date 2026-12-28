package domain

// Route is which conversation a visit starts with (FR-001).
type Route int

const (
	// RouteWelcome greets a computer that knows no tablet.
	RouteWelcome Route = iota
	// RouteConnect asks for a known tablet that does not answer.
	RouteConnect
	// RoutePrepare readies a tablet for the apps.
	RoutePrepare
	// RouteRepair readies it again after its software was updated.
	RouteRepair
	// RouteApps offers the apps.
	RouteApps
)

// Situation is everything the route is chosen from.
type Situation struct {
	// Known is true when this computer has met a tablet.
	Known bool
	// Answers is true when that tablet answered.
	Answers bool
	// Software is what the tablet runs now; PreparedFor is what it ran when it
	// was prepared, empty when it never was.
	Software    string
	PreparedFor string
	Preparation Preparation
}

// RouteFor chooses the route.
func RouteFor(s Situation) Route {
	switch {
	case !s.Known:
		return RouteWelcome
	case !s.Answers:
		return RouteConnect
	case s.PreparedFor != "" && s.PreparedFor != s.Software:
		return RouteRepair
	case s.Preparation.Ready(s.Software, s.PreparedFor):
		return RouteApps
	}
	return RoutePrepare
}

// Ready tells whether apps can run: AppLoad is running or it only needs
// starting, having been prepared for this very software.
func (p Preparation) Ready(software, preparedFor string) bool {
	return p.Installed && (p.Running || preparedFor == software)
}
