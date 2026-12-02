package interval

import (
	"errors"
	"fmt"
)

type Interval struct {
	Start int
	End   int
}

func (a Interval) Intersection(b Interval) (Interval, error) {
	var result Interval
	var err error
	if a.End < b.Start || b.End < a.Start {
		result = a
		err = errors.New("no intersection")
		return result, err
	}
	return Interval{max(a.Start, b.Start), min(a.End, b.End)}, nil
}

// [1-2] - [3-4] = [1-2]
// [1-4] - [2-3] = [1-1], [4-4]
// [1-3] - [2-4] = [1-1]
// [2-4] - [1-3] = [4-4]
// [3-4] - [1-2] = [3-4]
// [2-3] - [1-4] =
func (a Interval) Minus(b Interval) []Interval {
	var results []Interval
	if a.End < b.Start || b.End < a.Start {
		results = append(results, a)
		return results
	}
	if a.Start < b.Start {
		results = append(results, Interval{a.Start, b.Start - 1})
	}
	if b.End < a.End {
		results = append(results, Interval{b.End + 1, a.End})
	}
	return results
}

func (a Interval) Union(b Interval) (Interval, error) {
	if a.End < b.Start || b.End < a.Start {
		return Interval{}, errors.New("no union")
	}

	return Interval{min(a.Start, b.Start), max(a.End, b.End)}, nil
}

func (a Interval) Contains(b Interval) bool {
	return a.Start <= b.Start && b.End <= a.End
}

func (a Interval) ContainsValue(v int) bool {
	return a.Start <= v && v <= a.End
}

func (a Interval) Equals(b Interval) bool {
	return a.Start == b.Start && a.End == b.End
}

func (a Interval) Intersects(b Interval) bool {
	return a.End >= b.Start && b.End >= a.Start
}

func (a Interval) String() string {
	return "[" + fmt.Sprintf("%d", a.Start) + "," + fmt.Sprintf("%d", a.End) + "]"
}

func (a Interval) Less(b Interval) bool {
	if a.Start == b.Start {
		return a.End < b.End
	}
	return a.Start < b.Start
}
