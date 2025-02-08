package calculator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvenOrOdd(t *testing.T) {
	tests := []struct {
		title  string
		input  int
		expect string
	}{
		{title: "even", input: 2, expect: "even"},
		{title: "odd", input: 1, expect: "odd"},
	}

	for _, test := range tests {
		t.Run(test.title, func(t *testing.T) {
			actual := EvenOrOdd(test.input)
			assert.Equal(t, test.expect, actual)
		})
	}
}
