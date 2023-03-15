package helpers

import (
	"testing"
)

type UnitTest struct {
	input    float32
	expected float32
}

func Test_ToFixed(t *testing.T) {
	utils := Utils{}

	unitTests := []UnitTest{
		{input: 0.30000001192092896, expected: 0.3},
		{input: 0.15000000596046448, expected: 0.15},
		{input: 0.25999999046325684, expected: 0.26},
	}

	for _, unitTest := range unitTests {
		fixed := utils.ToFixed(unitTest.input, 2)
		if fixed != unitTest.expected {
			t.Errorf("Expected: %f but got %f", unitTest.expected, fixed)
		}
	}

}
