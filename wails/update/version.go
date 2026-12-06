// Package update checks GitHub for a newer Book Tracker release, downloads and
// verifies it, swaps it in for the running executable, and relaunches on request.
package update

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a three-part numeric version.
type Version struct{ Major, Minor, Patch int }

const versionParts = 3

// ParseVersion reads "X.Y.Z" or "vX.Y.Z". "dev" and anything else fails.
func ParseVersion(text string) (Version, error) {
	parts := strings.Split(strings.TrimPrefix(text, "v"), ".")
	if len(parts) != versionParts {
		return Version{}, fmt.Errorf("version %q is not in X.Y.Z form", text)
	}
	var nums [versionParts]int
	for i, part := range parts {
		n, err := parseComponent(part)
		if err != nil {
			return Version{}, fmt.Errorf("version %q is not in X.Y.Z form", text)
		}
		nums[i] = n
	}
	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2]}, nil
}

func parseComponent(part string) (int, error) {
	if part == "" {
		return 0, fmt.Errorf("empty component")
	}
	for _, r := range part {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number")
		}
	}
	return strconv.Atoi(part)
}

// CompareVersions returns -1, 0 or 1 as a is older than, equal to, or newer than b.
func CompareVersions(a, b Version) int {
	for _, pair := range [versionParts][2]int{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if pair[0] < pair[1] {
			return -1
		}
		if pair[0] > pair[1] {
			return 1
		}
	}
	return 0
}

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }
