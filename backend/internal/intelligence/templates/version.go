package templates

import "fmt"

// Version identifies an immutable playbook revision using semantic
// major.minor.patch numbering. Compatibility policy is owned by the
// template publisher, not inferred from the numeric values.
type Version struct {
	Major uint16 `json:"major"`
	Minor uint16 `json:"minor"`
	Patch uint16 `json:"patch"`
}

// IsValid reports whether at least one version component is non-zero.
func (v Version) IsValid() bool {
	return v.Major != 0 || v.Minor != 0 || v.Patch != 0
}

// String returns the canonical major.minor.patch representation.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare compares two versions lexicographically by major, minor and patch.
// It returns -1, 0 or 1.
func (v Version) Compare(other Version) int {
	if v.Major < other.Major {
		return -1
	}
	if v.Major > other.Major {
		return 1
	}
	if v.Minor < other.Minor {
		return -1
	}
	if v.Minor > other.Minor {
		return 1
	}
	if v.Patch < other.Patch {
		return -1
	}
	if v.Patch > other.Patch {
		return 1
	}
	return 0
}
