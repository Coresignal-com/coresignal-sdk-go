package coresignal

import (
	"regexp"
	"testing"
)

func TestVersionIsSemantic(t *testing.T) {
	number := `(0|[1-9]\d*)`
	pattern := regexp.MustCompile(`^` + number + `\.` + number + `\.` + number + `(-rc\.` + number + `)?$`)
	if !pattern.MatchString(Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH or MAJOR.MINOR.PATCH-rc.N without leading zeros", Version)
	}
}
