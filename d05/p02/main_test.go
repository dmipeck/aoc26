package main

import (
	_ "embed"
	"testing"
)

//go:embed input_test.txt
var input string

func TestAnswer(t *testing.T) {
	got := run(input)
	want := 35332647
	if got != want {
		t.Logf("want %d, got %d", want, got)
		t.FailNow()
	}
}

func TestParse(t *testing.T) {
	got, err := parse(input)
	if err != nil {
		t.Logf("failed to parse: %s", err.Error())
		t.FailNow()
	}
	if len(got) == 0 {
		t.Logf("got empty slice")
		t.FailNow()
	}
}

func TestAdd(t *testing.T) {
	add := parseAdd("3")
	got0 := add(0)
	if got0 != 3 {
		t.Logf("want %d, got %d", 3, got0)
		t.FailNow()
	}

	got1 := add(3)
	if got1 != 33 {
		t.Logf("want %d, got %d", 33, got1)
		t.FailNow()
	}
}

func TestReplace(t *testing.T) {
	rep0 := parseReplace("1->8")
	got0 := rep0(101)
	if got0 != 808 {
		t.Logf("want %d, got %d", 33, got0)
		t.FailNow()
	}
}
