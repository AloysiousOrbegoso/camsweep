package wifi

import "context"

// CurrentName returns the name of the Wi-Fi network this computer is on. It is
// "" when there is none, or when the system will not say: macOS needs a
// permission CamSweep does not ask for just to show a name, and Windows may
// need location access.
func CurrentName(ctx context.Context) string { return currentName(ctx) }
