package helper

import "testing"

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("rohim")

	if result != "Hello rohim" {

		// error
		panic("Result is not Hello rohim")

	}
}
