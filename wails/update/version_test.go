package update

import "testing"

func TestParseVersion(t *testing.T) {
	// Requirement: release tags ("v0.9.0") and the baked-in build version
	// ("0.9.0") must name the same version; "dev" and garbage must fail to
	// parse so a local build never offers to "update" itself.
	cases := []struct {
		text    string
		want    Version
		wantErr bool
	}{
		{text: "1.2.3", want: Version{Major: 1, Minor: 2, Patch: 3}},
		{text: "v1.2.3", want: Version{Major: 1, Minor: 2, Patch: 3}},
		{text: "dev", wantErr: true},
		{text: "", wantErr: true},
		{text: "1.2", wantErr: true},
		{text: "1.2.3.4", wantErr: true},
		{text: "1.2.x", wantErr: true},
		{text: "-1.2.3", wantErr: true},
		{text: "1.2.3-beta", wantErr: true},
		{text: "1..3", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			got, err := ParseVersion(c.text)
			if (err != nil) != c.wantErr {
				t.Fatalf("ParseVersion(%q) err = %v, wantErr %v", c.text, err, c.wantErr)
			}
			if !c.wantErr && got != c.want {
				t.Errorf("ParseVersion(%q) = %+v, want %+v", c.text, got, c.want)
			}
		})
	}
}

func TestCompareVersions(t *testing.T) {
	// Requirement: "newer" is decided numerically per component, not textually
	// (1.10.0 is newer than 1.9.0).
	cases := []struct {
		name string
		a, b string
		want int
	}{
		{"equal", "1.2.3", "1.2.3", 0},
		{"equal ignoring v", "v1.2.3", "1.2.3", 0},
		{"patch bump", "1.2.4", "1.2.3", 1},
		{"minor beats patch", "1.3.0", "1.2.9", 1},
		{"major beats minor", "2.0.0", "1.9.9", 1},
		{"older", "1.2.3", "1.2.4", -1},
		{"two digit components", "1.10.0", "1.9.0", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, _ := ParseVersion(c.a)
			b, _ := ParseVersion(c.b)
			if got := CompareVersions(a, b); got != c.want {
				t.Errorf("CompareVersions(%s,%s) = %d, want %d", c.a, c.b, got, c.want)
			}
		})
	}
}

func TestVersionString(t *testing.T) {
	// Requirement: the version shown in the banner has no leading "v".
	v, _ := ParseVersion("v0.9.0")
	if v.String() != "0.9.0" {
		t.Errorf("String() = %q", v.String())
	}
}
