package domain

// SetupRoute is what one run of the setup program is for.
type SetupRoute string

// The routes.
const (
	// SetupInstall puts InkFoundry on a computer that has none.
	SetupInstall SetupRoute = "install"
	// SetupUpdate and SetupGoBack put another version in place of the one there.
	SetupUpdate SetupRoute = "update"
	SetupGoBack SetupRoute = "goback"
	// SetupManage is for the version that setup carries itself.
	SetupManage SetupRoute = "manage"
	// SetupOutrun is for the copy of setup that Windows opens, once InkFoundry has updated itself
	// past it: what that copy carries would only be a step back.
	SetupOutrun SetupRoute = "outrun"
	// SetupRemove is for one who asked Windows to uninstall InkFoundry.
	SetupRemove SetupRoute = "remove"
)

// SetupFacts is all that decides the route.
type SetupFacts struct {
	// Installed is the version Windows lists, empty when it lists none; Carried is setup's own.
	Installed, Carried string
	// Resident is true of the copy of setup that is kept beside InkFoundry.
	Resident bool
	// Removal is true when Windows was asked to uninstall.
	Removal bool
}

// Route decides once what the whole run is about (FR-121).
func (f SetupFacts) Route() SetupRoute {
	if f.Installed == "" {
		return SetupInstall
	}
	if f.Removal {
		return SetupRemove
	}
	switch order, err := Compare(f.Carried, f.Installed); {
	case err != nil:
		// A version nobody can read is replaced like one that is not there.
		return SetupInstall
	case order > 0:
		return SetupUpdate
	case order == 0:
		return SetupManage
	case f.Resident:
		return SetupOutrun
	}
	return SetupGoBack
}
