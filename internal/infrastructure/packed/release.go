package packed

import (
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"

	"inkwhisky/internal/application"
)

// The protected name that is under appeal, with how many days before a release its standing must have been read.
const (
	appealed   = "english"
	mostDays   = 14
	readLayout = "2 January 2006"
)

// Releasable says why the app may not be released today; nil if it may (FR-065).
func Releasable(h application.Held, now time.Time) error {
	i := slices.IndexFunc(h.Almanac.Things, func(t almanac.Thing) bool { return t.Sort == "law" && t.ID == appealed })
	if i < 0 {
		return fmt.Errorf("there is no law %s", appealed)
	}
	for _, f := range h.Almanac.Things[i].Facts {
		if f.Name != "Read" {
			continue
		}
		day, err := time.Parse(readLayout, f.Value)
		if err != nil {
			return fmt.Errorf("the day of reading of %s: %w", appealed, err)
		}
		if old := dates.Of(now).Since(dates.Of(day)); old > mostDays {
			return fmt.Errorf("the standing of %s was read %d days ago: read it again, %d are the most", appealed, old, mostDays)
		}
		return nil
	}
	return fmt.Errorf("%s has no day of reading", appealed)
}
