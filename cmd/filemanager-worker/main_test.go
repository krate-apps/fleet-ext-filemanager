package main

import "testing"

func TestJoinDest(t *testing.T) {
	if got := joinDest("/data/dl/", "a.txt"); got != "/data/dl/a.txt" {
		t.Fatalf("%q", got)
	}
}

func TestRunBulkRequiresConfirm(t *testing.T) {
	_, err := runBulk("remove", []string{"/x"}, "", false)
	if err == nil || err.Error() != "confirm:true required for remove" {
		t.Fatalf("%v", err)
	}
}

func TestRunBulkRequiresOp(t *testing.T) {
	_, err := runBulk("nope", []string{"/x"}, "/y", true)
	if err == nil {
		t.Fatal("expected op error")
	}
}
