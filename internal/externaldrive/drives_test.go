package externaldrive

import "testing"

func TestUnique(t *testing.T) {
	drives := unique([]Drive{
		{Name: "One", Path: "/Volumes/One"},
		{Name: "Duplicate", Path: "/Volumes/One"},
		{Name: "Two", Path: "/Volumes/Two"},
	})
	if len(drives) != 2 || drives[0].Name != "One" || drives[1].Name != "Two" {
		t.Fatalf("unexpected drives: %#v", drives)
	}
}
