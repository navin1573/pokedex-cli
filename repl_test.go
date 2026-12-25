package main

import "testing"

func TestCleanInput(t *testing.T){
	
	cases:= []struct  {
		input string
		expected []string
	}{
		{
			input: "    hello world     ",
			expected: []string{"hello", "world"},
		},
		{
			input: "MINECRAFT ALEX STEVE",
			expected: []string{"minecraft","alex","steve"},
		},
	}
	
	for _,c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("length dont match")
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if(word!=expectedWord) {
				t.Errorf("word and expected word isnt same")
			}
		}
	}
	}