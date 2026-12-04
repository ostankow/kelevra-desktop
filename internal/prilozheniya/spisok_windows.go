//go:build windows

package prilozheniya

import (
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func Spisok() []Programma {
	result := []Programma{}
	seen := map[string]bool{}
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		for _, view := range []uint32{registry.WOW64_64KEY, registry.WOW64_32KEY} {
			k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths`, registry.READ|view)
			if err != nil {
				continue
			}
			names, _ := k.ReadSubKeyNames(-1)
			for _, name := range names {
				sub, err := registry.OpenKey(k, name, registry.READ)
				if err != nil {
					continue
				}
				p, _, err := sub.GetStringValue("")
				sub.Close()
				if err != nil {
					continue
				}
				p = strings.Trim(p, "\"")
				key := strings.ToLower(p)
				if seen[key] || !strings.EqualFold(filepath.Ext(p), ".exe") {
					continue
				}
				if stat, err := os.Stat(p); err != nil || stat.IsDir() {
					continue
				}
				seen[key] = true
				result = append(result, Programma{Imya: filepath.Base(p), Put: p})
			}
			k.Close()
		}
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i].Imya) < strings.ToLower(result[j].Imya) })
	return result
}
