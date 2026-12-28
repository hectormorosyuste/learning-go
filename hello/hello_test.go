package main

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Chris")
	want := "Hello, Chris"

	if got != want {
		t.Errorf("El texto encontrado es: %q y el que se espera es: %q", got, want)
	}
}
