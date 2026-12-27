package main

import (
	"reflect"
	"testing"
)

func TestAnAreaIsClosedAlongTheEdgeOfItsTile(t *testing.T) {
	area := [][]point{{{-1, 1}, {3, 1}, {3, 2}, {-1, 2}, {-1, 1}}}
	if got := cut(area, 0, 0, 2, 10, true); !reflect.DeepEqual(got, [][]int{{0, 10, 20, 0, 0, 10, -20, 0}}) {
		t.Errorf("%v", got)
	}
	if got := cut(area, 0, 5, 2, 10, true); got != nil {
		t.Errorf("elsewhere there is %v", got)
	}
}

func TestALineThatComesBackIsTwoLines(t *testing.T) {
	line := [][]point{{{1, 1}, {3, 1}, {3, 1.5}, {1, 1.5}}}
	if got := cut(line, 0, 0, 2, 10, false); !reflect.DeepEqual(got, [][]int{{10, 10, 10, 0}, {20, 15, -10, 0}}) {
		t.Errorf("%v", got)
	}
}

func TestOnlyPointsThatDoNotMatterAreLeftOut(t *testing.T) {
	if got := simplify([]point{{0, 0}, {1, 0.001}, {2, 0}, {3, 1}}, 0.01); !reflect.DeepEqual(got, []point{{0, 0}, {2, 0}, {3, 1}}) {
		t.Errorf("%v", got)
	}
}
