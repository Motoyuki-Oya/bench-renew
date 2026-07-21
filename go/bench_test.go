package main

import (
	"reflect"
	"sort"
	"testing"
)

func TestIsImageFile(t *testing.T) {
	cases := map[string]bool{
		"test.txt": false,
		"test.jpg": true,
		"test.png": true,
		"TEST.JPG": true,
		"TEST.PNG": true,
		"testpng":  false,
		"testjpg":  false,
	}
	for file, want := range cases {
		if got := IsImageFile(file); got != want {
			t.Errorf("IsImageFile(%q) = %v, want %v", file, got, want)
		}
	}
}

func TestGenerate(t *testing.T) {
	list := Generate(8)
	if len(list) != 8 {
		t.Fatalf("len = %d, want 8", len(list))
	}
	want := []string{"0abcd.jpg", "1aaaa.txt", "2dcba.png", "3aaa.bbb"}
	if !reflect.DeepEqual(list[:4], want) {
		t.Errorf("prefix = %v, want %v", list[:4], want)
	}
}

func TestFiltersMatch(t *testing.T) {
	list := Generate(10_000)
	seq := FilterSequential(list)
	par := FilterParallel(list)

	if len(seq) != 5_000 {
		t.Errorf("sequential len = %d, want 5000", len(seq))
	}
	if !reflect.DeepEqual(seq, par) {
		t.Error("parallel result differs from sequential result")
	}
	if !sort.SliceIsSorted(seq, func(i, j int) bool { return seq[i] > seq[j] }) {
		t.Error("result is not in descending order")
	}
}
