package embiggen

import "testing"

func TestPartitionToResize(t *testing.T) {
	pt := &partitionTable{parts: []sfdiskLine{
		{dev: "/dev/vda1", attr: []string{"start=2324480", "size=5015519", "type=" + rootx8664GPTTypeID}},
		{dev: "/dev/vda13", attr: []string{"start=2048", "size=2095105", "type=BC13C2FF-59E6-4262-A352-B275FD6F7172"}},
		{dev: "/dev/vda14", attr: []string{"start=2099200", "size=8192", "type=21686148-6449-6E6F-744E-656564454649"}},
		{dev: "/dev/vda15", attr: []string{"start=2107392", "size=217088", "type=C12A7328-F81F-11D2-BA4B-00A0C93EC93B"}},
	}}

	part, err := pt.partitionToResize("/dev/vda1")
	if err != nil {
		t.Fatal(err)
	}
	if part.dev != "/dev/vda1" {
		t.Errorf("selected %s, want /dev/vda1", part.dev)
	}
	if _, err := pt.partitionToResize("/dev/vda15"); err == nil {
		t.Error("selected a partition that is followed by root")
	}
	if _, err := pt.partitionToResize("/dev/vda2"); err == nil {
		t.Error("selected a partition when the requested device is absent")
	}
}
