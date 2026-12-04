package konfig

import (
	"regexp"
	"testing"
)

func TestApplicationBypassSurvivesFullVPNAndDNSInterception(t *testing.T) {
	path := `C:\Program Files\Bank (Safe)\client.exe`
	for _, full := range []bool{false, true} {
		raw, _, err := Prigotovit(profil(t), Vybor{PolnyyVPN: full, PryamyePrilozheniya: []string{path}})
		if err != nil {
			t.Fatal(err)
		}
		d := razobrat(t, raw)
		route := d["route"].(map[string]any)
		if route["find_process"] != true {
			t.Fatal("process lookup not enabled")
		}
		if full && vyhodPryamoy(d, route["final"].(string)) {
			t.Fatal("full VPN leaked final route")
		}
		found := false
		seenApplication := false
		for _, raw := range route["rules"].([]any) {
			r := raw.(map[string]any)
			if patterns, ok := r["process_path_regex"].([]any); ok {
				found = true
				seenApplication = true
				if !vyhodPryamoy(d, r["outbound"].(string)) {
					t.Fatal("application not direct")
				}
				pattern, err := regexp.Compile(patterns[0].(string))
				if err != nil {
					t.Fatal(err)
				}
				if !pattern.MatchString(`c:\program files\bank (safe)\CLIENT.EXE`) || pattern.MatchString(path+".malware.exe") {
					t.Fatal("path matching escaped or case-sensitive")
				}
			} else if r["action"] == "hijack-dns" && seenApplication {
				t.Fatal("DNS interception after process bypass")
			}
			if full && r["action"] == "route" && r["domain_suffix"] != nil {
				t.Fatal("selective routing survived full VPN")
			}
		}
		if !found {
			t.Fatal("application rule missing")
		}
	}
}
func TestDefaultProfileHasNoApplicationBypass(t *testing.T) {
	raw, _, err := Prigotovit(profil(t), Vybor{})
	if err != nil {
		t.Fatal(err)
	}
	route := razobrat(t, raw)["route"].(map[string]any)
	for _, r := range route["rules"].([]any) {
		if r.(map[string]any)["process_path_regex"] != nil {
			t.Fatal("unexpected process exception")
		}
	}
}
