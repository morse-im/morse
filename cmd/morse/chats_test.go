package main

import "testing"

func TestValidateChatsLimit(t *testing.T) {
	for _, limit := range []int{0, -1, 101} {
		err := validateChatsLimit(limit)
		if err == nil {
			t.Fatalf("validateChatsLimit(%d) succeeded", limit)
		}
	}
	for _, limit := range []int{1, 50, 100} {
		err := validateChatsLimit(limit)
		if err != nil {
			t.Fatalf("validateChatsLimit(%d) = %v", limit, err)
		}
	}
}
