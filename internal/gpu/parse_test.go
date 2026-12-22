package gpu

import "testing"

func TestParseEngineInstance(t *testing.T) {
	cases := []struct {
		in      string
		pid     int
		luid    string
		engType string
		ok      bool
	}{
		{
			in:      "pid_16604_luid_0x00000000_0x00013485_phys_0_eng_5_engtype_3d",
			pid:     16604,
			luid:    "luid_0x00000000_0x00013485_phys_0",
			engType: "3d",
			ok:      true,
		},
		{
			in:      "pid_4_luid_0x00000000_0x0000ABCD_phys_1_eng_0_engtype_VideoDecode",
			pid:     4,
			luid:    "luid_0x00000000_0x0000ABCD_phys_1",
			engType: "videodecode",
			ok:      true,
		},
		{in: "pid_abc_luid_0x0_0x1_phys_0_eng_0_engtype_3d", ok: false},
		{in: "pid_12_luid_0x0_0x1_phys_0_eng_x_engtype_3d", ok: false},
		{in: "pid_12_luid_0x0_0x1_phys_0_eng_0_engtype_", ok: false},
		{in: "luid_0x0_0x1_phys_0", ok: false},
	}
	for _, tc := range cases {
		pid, luid, eng, ok := parseEngineInstance(tc.in)
		if ok != tc.ok || pid != tc.pid || luid != tc.luid || eng != tc.engType {
			t.Fatalf("parseEngineInstance(%q) = (%d,%q,%q,%v), want (%d,%q,%q,%v)",
				tc.in, pid, luid, eng, ok, tc.pid, tc.luid, tc.engType, tc.ok)
		}
	}
}

func TestParseProcMemInstance(t *testing.T) {
	pid, luid, ok := parseProcMemInstance("pid_16604_luid_0x00000000_0x00013485_phys_0")
	if !ok || pid != 16604 || luid != "luid_0x00000000_0x00013485_phys_0" {
		t.Fatalf("unexpected parse result: %d %q %v", pid, luid, ok)
	}
	for _, bad := range []string{
		"pid_16604_luid_0x0_0x1_phys_0_eng_0_engtype_3d",
		"luid_0x0_0x1_phys_0",
		"pid_1_luid_bad_phys_0",
		"",
	} {
		if _, _, ok := parseProcMemInstance(bad); ok {
			t.Fatalf("expected %q to fail", bad)
		}
	}
}

func BenchmarkParseEngineInstance(b *testing.B) {
	const sample = "pid_16604_luid_0x00000000_0x00013485_phys_0_eng_5_engtype_3d"
	for i := 0; i < b.N; i++ {
		_, _, _, _ = parseEngineInstance(sample)
	}
}
