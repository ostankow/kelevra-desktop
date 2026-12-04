package main

import (
	"errors"
	"testing"
)

func TestManualDownloadUpdatesInstalledServiceBeforeOpeningUI(t *testing.T) {
	running := "1.0.1"
	installs := 0
	err := proveritObnovlenieSluzhby("windows", true, false, 0, "1.0.4", obnovlenieSluzhbyDeystviya{
		FileVersion: "1.0.1", RunningVersion: running,
		Install:        func() error { installs++; running = "1.0.4"; return nil },
		WaitForVersion: func() bool { return running == "1.0.4" }})
	if err != nil || installs != 1 || running != "1.0.4" {
		t.Fatalf("manual update kept old service: installs=%d, version=%s, error=%v", installs, running, err)
	}
}
func TestManualServiceUpgradeGuards(t *testing.T) {
	for _, tc := range []struct {
		name, os, installedFile, running string
		installed, quiet                 bool
		pid                              int
	}{
		{name: "mac", os: "darwin", installed: true, installedFile: "1.0.1", running: "1.0.1"},
		{name: "fresh", os: "windows"},
		{name: "quiet", os: "windows", installed: true, quiet: true, installedFile: "1.0.1", running: "1.0.1"},
		{name: "updater-child", os: "windows", installed: true, pid: 42, installedFile: "1.0.1", running: "1.0.1"},
		{name: "current", os: "windows", installed: true, installedFile: "1.0.4", running: "1.0.4"},
		{name: "newer-installed-file", os: "windows", installed: true, installedFile: "1.0.5", running: "1.0.1"},
		{name: "newer-running", os: "windows", installed: true, installedFile: "1.0.3", running: "1.0.5"},
		{name: "unknown", os: "windows", installed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := proveritObnovlenieSluzhby(tc.os, tc.installed, tc.quiet, tc.pid, "1.0.4", obnovlenieSluzhbyDeystviya{FileVersion: tc.installedFile, RunningVersion: tc.running, Install: func() error { t.Fatal("unexpected installation"); return nil }, WaitForVersion: func() bool { t.Fatal("unexpected wait"); return false }})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestManualUpgradeCancellationDoesNotOpenStaleUI(t *testing.T) {
	cancelled := errors.New("UAC cancelled")
	err := proveritObnovlenieSluzhby("windows", true, false, 0, "1.0.4", obnovlenieSluzhbyDeystviya{FileVersion: "1.0.1", Install: func() error { return cancelled }, WaitForVersion: func() bool { t.Fatal("wait after cancellation"); return false }})
	if !errors.Is(err, cancelled) {
		t.Fatalf("cancellation swallowed: %v", err)
	}
	err = proveritObnovlenieSluzhby("windows", true, false, 0, "1.0.4", obnovlenieSluzhbyDeystviya{FileVersion: "1.0.1", Install: func() error { return nil }, WaitForVersion: func() bool { return false }})
	if err == nil {
		t.Fatal("old service version accepted after installer success")
	}
}
func TestStoppedServiceUsesInstalledFileVersion(t *testing.T) {
	called := false
	err := proveritObnovlenieSluzhby("windows", true, false, 0, "1.0.4", obnovlenieSluzhbyDeystviya{FileVersion: "1.0.1", Install: func() error { called = true; return nil }, WaitForVersion: func() bool { return true }})
	if err != nil || !called {
		t.Fatal("stopped old service not upgraded", err)
	}
}
