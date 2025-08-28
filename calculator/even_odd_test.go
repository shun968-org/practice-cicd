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

func TestIsEven(t *testing.T) {
	tests := []struct {
		title  string
		input  int
		expect bool
	}{
		{title: "even", input: 2, expect: true},
		{title: "odd", input: 1, expect: false},
	}

	for _, test := range tests {
		t.Run(test.title, func(t *testing.T) {
			actual := IsEven(test.input)
			assert.Equal(t, test.expect, actual)
		})
	}
}

func TestIsPositive(t *testing.T) {
	tests := []struct {
		title  string
		input  int
		expect bool
	}{
		{title: "positive", input: 1, expect: true},
		{title: "zero", input: 0, expect: false},
		{title: "negative", input: -1, expect: false},
		{title: "large positive", input: 100, expect: true},
		{title: "large negative", input: -100, expect: false},
	}

	for _, test := range tests {
		t.Run(test.title, func(t *testing.T) {
			actual := IsPositive(test.input)
			assert.Equal(t, test.expect, actual)
		})
	}
}
