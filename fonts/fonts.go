// Package fonts optionally embeds the IBM Plex fonts for offline use.
// Calling Register is only needed once, before starting the MyGo application.
// Importing carbon without this package adds no font files to the executable.
package fonts

import (
	"embed"
	"fmt"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed *.ttf
var files embed.FS

var register = sync.OnceValue(func() error {
	names, err := files.ReadDir(".")
	if err != nil {
		return err
	}
	for _, entry := range names {
		family := "IBM Plex Sans"
		if strings.HasPrefix(entry.Name(), "IBMPlexMono-") {
			family = "IBM Plex Mono"
		}
		data, err := files.ReadFile(entry.Name())
		if err != nil {
			return err
		}
		if err = ui.RegisterFont(data, family); err != nil {
			return fmt.Errorf("register %s: %w", entry.Name(), err)
		}
	}
	return nil
})

// Register loads Plex Sans Light, Regular, SemiBold and Bold, and Plex Mono
// Regular. It is safe to call more than once.
func Register() error { return register() }
