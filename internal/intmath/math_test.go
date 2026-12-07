package intmath

import "testing"

func TestAbs(t *testing.T) {
	cases := []struct {
		input    int
		expected uint64
	}{
		{
			input:    5,
			expected: 5,
		}, {
			input:    -5,
			expected: 5,
		}, {
			input:    0,
			expected: 0,
		},
	}

	for _, c := range cases {
		result := Abs(c.input)
		if result != c.expected {
			t.Errorf(
				"Fail: case %d\nExpected %d\nActual %d\n", c.input, c.expected, result,
			)
		}
	}
}
