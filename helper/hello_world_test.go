package helper

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

//asertion vs require

func TestHelloAsertion(t *testing.T) {
	result := HelloWorld("rohim")

	assert.Equal(t, "Hello rohmah", result, "Result must be 'Hello rohmah'")

	fmt.Println("End program") //excuted

}
func TestHelloRequire(t *testing.T) {
	result := HelloWorld("kipor")

	require.Equal(t, "Hello kipor", result, "Result must be 'Hello kipor'")

	fmt.Println("End program") // not excuted

}

//table test with subtest

func TestHelloTables(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "testRohim",
			request:  "rohim",
			expected: "Hello rohim",
		},
		{
			name:     "testKipor",
			request:  "kipor",
			expected: "Hello kipor",
		},

		{
			name:     "testSulaiman",
			request:  "sulaiman",
			expected: "Hello sulaiman",
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			require.Equal(t, test.expected, result)
		})

	}
}
