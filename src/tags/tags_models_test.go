package tags

import "testing"

type UnitTest struct {
	input    string
	expected []Tag
}

func Test_ToFixed(t *testing.T) {

	unitTests := []UnitTest{
		{input: "Madera,1|Antiguo,4", expected: []Tag{{Id: 1, Name: "Madera"}, {Id: 4, Name: "Antiguo"}}},
		{input: "Forja,2|Anillo,3", expected: []Tag{{Id: 2, Name: "Forja"}, {Id: 3, Name: "Anillo"}}},
		{input: "Pancho,56|Gallo,100", expected: []Tag{{Id: 56, Name: "Pancho"}, {Id: 100, Name: "Gallo"}}},
	}

	for _, unitTest := range unitTests {
		got := new(Tag).FromConcat(unitTest.input)
		if new(Tag).slicesEqual(got, unitTest.expected) == false {
			t.Errorf("Expected: %p but got %p", unitTest.expected, got)
		}
	}

}
