package konfig

import (
	"fmt"
	"regexp"
	"strings"
)

// Full VPN changes Internet routes, retaining DNS interception and explicit rejects.
// Local/private routes and the protected home network are added afterwards.
func polnyyVPN(d map[string]any) error {
	tag := tunnelnyyVyhod(d)
	if tag == "" {
		return fmt.Errorf("VPN outbound missing")
	}
	route, _ := d["route"].(map[string]any)
	if route == nil {
		route = map[string]any{}
		d["route"] = route
	}
	rules, _ := route["rules"].([]any)
	kept := make([]any, 0, len(rules))
	for _, raw := range rules {
		rule, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		action, _ := rule["action"].(string)
		if action != "" && action != "route" {
			kept = append(kept, raw)
		}
	}
	route["rules"] = kept
	route["final"] = tag
	return nil
}

func pryamyePrilozheniya(d map[string]any, paths []string) {
	if len(paths) == 0 {
		return
	}
	route, _ := d["route"].(map[string]any)
	if route == nil {
		route = map[string]any{}
		d["route"] = route
	}
	direct := ""
	outbounds, _ := d["outbounds"].([]any)
	for _, raw := range outbounds {
		if o, ok := raw.(map[string]any); ok && o["type"] == "direct" {
			direct, _ = o["tag"].(string)
			break
		}
	}
	if direct == "" {
		direct = "kelevra-app-direct"
		d["outbounds"] = append(outbounds, map[string]any{"type": "direct", "tag": direct})
	}
	patterns := make([]string, 0, len(paths))
	for _, p := range paths {
		patterns = append(patterns, "(?i)^"+regexp.QuoteMeta(strings.ReplaceAll(p, "/", `\`))+"$")
	}
	rule := map[string]any{"process_path_regex": patterns, "action": "route", "outbound": direct}
	rules, _ := route["rules"].([]any)
	// Sniff and DNS interception must run before application routing.
	index := 0
	for index < len(rules) {
		r, ok := rules[index].(map[string]any)
		if !ok || (r["action"] != "sniff" && r["action"] != "hijack-dns") {
			break
		}
		index++
	}
	route["rules"] = append(append(append([]any{}, rules[:index]...), rule), rules[index:]...)
	route["find_process"] = true
}
