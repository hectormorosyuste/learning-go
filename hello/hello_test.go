package main

import "testing"

func TestHello(t *testing.T) {

	t.Run("Comprobación de nombres", func(t *testing.T) {

		got := Hello("Chris")
		want := "Hello, Chris"

		if got != want {
			t.Errorf("El texto encontrado es: %q y el que se espera es: %q", got, want)
		}

	})

	t.Run("Texto vacio devuelve Hello, World", func(t *testing.T) {
		got := Hello("")
		want := "Hello, World"

		if got != want {
			t.Errorf("El texto encontrado es: %q y el que se espera es: %q", got, want)
		}

	})

}
