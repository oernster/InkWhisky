package packed

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/almanac"

	"inkwhisky/internal/application"
)

// FR-065: the release check fails if the day of reading is older than 14 days, is not a day or is missing.
func TestTheProtectedNameIsReadBeforeARelease(t *testing.T) {
	t.Parallel()
	read := time.Date(2026, time.December, 29, 0, 0, 0, 0, time.UTC)
	if err := Releasable(loaded(t), read.AddDate(0, 0, mostDays)); err != nil {
		t.Error(err)
	}
	law := func(h application.Held) *almanac.Thing {
		for i := range h.Almanac.Things {
			if one := &h.Almanac.Things[i]; one.Sort == "law" && one.ID == appealed {
				return one
			}
		}
		t.Fatal("no such law")
		return nil
	}
	for want, change := range map[string]func(*almanac.Thing){
		"15 days ago":       func(*almanac.Thing) {},
		"no day of reading": func(l *almanac.Thing) { l.Facts = nil },
		"parsing time":      func(l *almanac.Thing) { l.Facts[len(l.Facts)-1].Value = "soon" },
		"no law":            func(l *almanac.Thing) { l.ID = "another" },
	} {
		h := loaded(t)
		change(law(h))
		if err := Releasable(h, read.AddDate(0, 0, mostDays+1)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", want, err)
		}
	}
}

func loaded(t *testing.T) application.Held {
	t.Helper()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return h
}
