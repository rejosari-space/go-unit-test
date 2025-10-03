package helper

import (
	"fmt"
	"testing"
)

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("kipor")

	if result != "Hello rohim" {

		// error
		t.Error("Result must be 'Hello rohim'") //catch error message

		fmt.Println("End program") //excuted

	}
}

func TestHelloMartin(t *testing.T) {
	result := HelloWorld("supri")

	if result != "Hello martin" {

		// error
		t.Fatal("Result must be 'Hello martin'") //catch error message

		fmt.Println("End program") // not excuted

	}
}
