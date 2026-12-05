package collector

import (
	"strings"
	"testing"
)

const fixtureOutput = "meta\thostname\tpindul\n" +
	"meta\tos\tDebian GNU/Linux 13 (trixie)\n" +
	"meta\tkernel\t6.12.41\n" +
	"meta\tcores\t4\n" +
	"meta\tmem_total\t8192\n" +
	"meta\tmanager\tsystemd\n" +
	"meta\tts\t1733400000\n" +
	"disk\t/\t100000\t40000\t60000\n" +
	"disk\t/data\t50000\t10000\t40000\n" +
	"disk\t/zero\t0\t0\t0\n" +
	"unitfile\tcaddy.service\tenabled\n" +
	"unitfile\tcron.service\tenabled\n" +
	"unit\tcaddy.service\tactive\trunning\n" +
	"unit\tcron.service\tfailed\tfailed\n" +
	"unit\torphan.service\tinactive\tdead\n" +
	"super\tworker\tRUNNING\t4242\n" +
	"super\tbroken\tFATAL\t-\n" +
	"unknown\tline\tignored\n"

func TestParseSnapshot(t *testing.T) {
	snap := ParseSnapshot(fixtureOutput, 999)

	if snap.TS != 1733400000 {
		t.Errorf("TS = %d, want 1733400000", snap.TS)
	}
	if snap.Meta["hostname"] != "pindul" {
		t.Errorf("hostname = %q, want pindul", snap.Meta["hostname"])
	}
	if snap.Meta["os"] != "Debian GNU/Linux 13 (trixie)" {
		t.Errorf("os = %q", snap.Meta["os"])
	}
	if len(snap.Disks) != 2 {
		t.Fatalf("disks = %d, want 2 (zero-total disk dropped)", len(snap.Disks))
	}
	if len(snap.Units) != 3 {
		t.Fatalf("units = %d, want 3", len(snap.Units))
	}
	// Sorted by name, enabled merged from unitfile lines.
	if snap.Units[0].Name != "caddy.service" || snap.Units[0].Enabled != "enabled" || snap.Units[0].Active != "active" {
		t.Errorf("units[0] = %+v", snap.Units[0])
	}
	if snap.Units[2].Name != "orphan.service" || snap.Units[2].Enabled != "unknown" {
		t.Errorf("units[2] = %+v, want orphan with unknown enabled", snap.Units[2])
	}
	if len(snap.Supers) != 2 {
		t.Fatalf("supers = %d, want 2", len(snap.Supers))
	}
	if snap.Supers[0].PID == nil || *snap.Supers[0].PID != 4242 {
		t.Errorf("supers[0].PID = %v, want 4242", snap.Supers[0].PID)
	}
	if snap.Supers[1].PID != nil {
		t.Errorf("supers[1].PID = %v, want nil for '-'", *snap.Supers[1].PID)
	}
}

func TestParseSnapshotFallsBackToGivenTS(t *testing.T) {
	snap := ParseSnapshot("meta\thostname\tnots\n", 55)

	if snap.TS != 55 {
		t.Errorf("TS = %d, want fallback 55", snap.TS)
	}
	if len(snap.Units) != 0 || len(snap.Disks) != 0 {
		t.Errorf("empty sections should stay empty non-nil-ish: %+v", snap)
	}
}

func TestParseSnapshotToleratesShortLines(t *testing.T) {
	snap := ParseSnapshot("meta\nmeta\tlonely\nunit\tonly.service\nsuper\tone\n\n", 7)

	if snap.Meta["lonely"] != "" {
		t.Errorf("lonely meta = %q, want empty", snap.Meta["lonely"])
	}
	if len(snap.Units) != 1 || snap.Units[0].Active != "unknown" || snap.Units[0].Sub != "" {
		t.Errorf("units = %+v", snap.Units)
	}
	if len(snap.Supers) != 1 || snap.Supers[0].State != "UNKNOWN" || snap.Supers[0].PID != nil {
		t.Errorf("supers = %+v", snap.Supers)
	}
}

func TestPrimaryDiskPrefersRoot(t *testing.T) {
	snap := ParseSnapshot("disk\t/data\t999999\t1\t1\ndisk\t/\t10\t3\t7\n", 0)

	disk := PrimaryDisk(snap)
	if disk.Mount != "/" || disk.Total != 10 || disk.Used != 3 {
		t.Errorf("PrimaryDisk = %+v, want root", disk)
	}
}

func TestPrimaryDiskFallsBackToBiggest(t *testing.T) {
	snap := ParseSnapshot("disk\t/a\t10\t1\t9\ndisk\t/b\t20\t2\t18\n", 0)

	disk := PrimaryDisk(snap)
	if disk.Mount != "/b" {
		t.Errorf("PrimaryDisk = %+v, want biggest /b", disk)
	}
	if got := PrimaryDisk(Snapshot{}); got.Total != 0 || got.Mount != "" {
		t.Errorf("PrimaryDisk(empty) = %+v, want zero", got)
	}
}

func TestScriptIsTheEmbeddedCollector(t *testing.T) {
	if !strings.Contains(Script(), "list-unit-files") {
		t.Error("embedded script does not look like the collector")
	}
}

func TestKeyPathFor(t *testing.T) {
	def := "/keys/id_ed25519"
	if got := keyPathFor(nil, def); got != def {
		t.Errorf("nil key path = %q, want default %q", got, def)
	}
	blank := "  "
	if got := keyPathFor(&blank, def); got != def {
		t.Errorf("blank key path = %q, want default %q", got, def)
	}
	custom := "/other/key"
	if got := keyPathFor(&custom, def); got != custom {
		t.Errorf("custom key path = %q, want %q", got, custom)
	}
	tilde := "~/mykey"
	got := keyPathFor(&tilde, def)
	if strings.HasPrefix(got, "~") || !strings.HasSuffix(got, "mykey") {
		t.Errorf("tilde key path = %q, want expanded home + mykey", got)
	}
}

func TestShellQuote(t *testing.T) {
	if got := ShellQuote("abc"); got != "'abc'" {
		t.Errorf("ShellQuote(abc) = %q", got)
	}
	if got := ShellQuote("a'b"); got != `'a'\''b'` {
		t.Errorf("ShellQuote(a'b) = %q", got)
	}
}
