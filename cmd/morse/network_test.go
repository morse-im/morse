package main

import "testing"

func TestValidateLoopbackAddr(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:0", "localhost:8080", "[::1]:8080"} {
		err := validateLoopbackAddr(addr)
		if err != nil {
			t.Errorf("validateLoopbackAddr(%q) = %v", addr, err)
		}
	}
	for _, addr := range []string{"0.0.0.0:8080", ":8080", "192.0.2.1:8080", "example.com:8080"} {
		err := validateLoopbackAddr(addr)
		if err == nil {
			t.Errorf("validateLoopbackAddr(%q) succeeded", addr)
		}
	}
}
