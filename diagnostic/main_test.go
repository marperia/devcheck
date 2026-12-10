package main

import "testing"

func TestUnavailableCommand(t *testing.T) {
	x := run(cmd("devcheck-nonexistent-command-1234567"))
	if x.Status != "unavailable" {
		t.Fatal(x)
	}
}
func TestUnavailableFile(t *testing.T) {
	r := Report{}
	r.file("test", "/nonexistent-devcheck-1234567")
	if len(r.Checks) != 1 || r.Checks[0].Status != "unavailable" {
		t.Fatal(r)
	}
}
func TestAndroidMissingADB(t *testing.T) {
	r := Report{}
	r.android("devcheck-nonexistent-adb-1234567", "", false)
	if r.Platform != "android-adb" || len(r.Checks) != 1 || r.Checks[0].Status != "unavailable" {
		t.Fatal(r)
	}
}
