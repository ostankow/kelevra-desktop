package main

import (
	"debug/buildinfo"
	"fmt"
	"github.com/HRYNdev/kelevra-desktop/internal/kopiya"
	"github.com/HRYNdev/kelevra-desktop/internal/obnovlenie"
	"github.com/HRYNdev/kelevra-desktop/internal/podpiska"
	"github.com/HRYNdev/kelevra-desktop/internal/vinsluzhba"
	"log"
	"regexp"
	"time"
)

var versionFlag = regexp.MustCompile(`(?:^|\s)-X\s*github\.com/HRYNdev/kelevra-desktop/internal/podpiska\.Versiya=([^\s"']+)`)

func versiyaFayla(put string) string {
	info, err := buildinfo.ReadFile(put)
	if err != nil {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == "-ldflags" {
			match := versionFlag.FindStringSubmatch(setting.Value)
			if len(match) == 2 {
				return match[1]
			}
		}
	}
	return ""
}

type obnovlenieSluzhbyDeystviya struct {
	FileVersion    string
	RunningVersion string
	Install        func() error
	WaitForVersion func() bool
}

// Only a manual launch of a demonstrably newer version requests UAC.
// A newer installed file must never be replaced with an older download.
func proveritObnovlenieSluzhby(osName string, installed, quiet bool, changePID int, current string, d obnovlenieSluzhbyDeystviya) error {
	if osName != "windows" || !installed || quiet || changePID != 0 {
		return nil
	}
	if d.FileVersion != "" && obnovlenie.Sravnit(d.FileVersion, current) > 0 {
		return nil
	}
	old := d.RunningVersion
	if old == "" {
		old = d.FileVersion
	}
	if old == "" || obnovlenie.Sravnit(current, old) <= 0 {
		return nil
	}
	if err := d.Install(); err != nil {
		return fmt.Errorf("Обновление службы с %s до %s не выполнено. Обновление не подтверждено.\n\n%w", old, current, err)
	}
	if !d.WaitForVersion() {
		return fmt.Errorf("Установщик завершился, но служба версии %s ещё не ответила. Старый интерфейс открываться не будет. Запустите «Румб ВПН» повторно; если проблема повторится, нужен журнал приложения.", current)
	}
	return nil
}

func obnovitSluzhbuPriRuchnomZapuske(osName string, installed, quiet bool, changePID int, papka string) (bool, error) {
	if osName != "windows" || !installed || quiet || changePID != 0 {
		return false, nil
	}
	installedFile := vinsluzhba.PutUstanovlennoy()
	running := ""
	if address, ok := kopiya.Nayti(papka); ok {
		running = versiyaSluzhby(address)
	}
	didInstall := false
	err := proveritObnovlenieSluzhby(osName, installed, quiet, changePID, podpiska.Versiya, obnovlenieSluzhbyDeystviya{
		FileVersion: versiyaFayla(installedFile), RunningVersion: running,
		Install: func() error {
			log.Printf("updating installed Windows service to %s", podpiska.Versiya)
			if err := poprositUstanovkuSluzhby(0); err != nil {
				return err
			}
			didInstall = true
			return nil
		},
		WaitForVersion: func() bool {
			deadline := time.Now().Add(srokPodnyatiyaSluzhby)
			for time.Now().Before(deadline) {
				if address, ok := kopiya.Nayti(papka); ok {
					v := versiyaSluzhby(address)
					if v != "" && obnovlenie.Sravnit(v, podpiska.Versiya) >= 0 {
						return true
					}
				}
				time.Sleep(200 * time.Millisecond)
			}
			return false
		}})
	return didInstall && err == nil, err
}
