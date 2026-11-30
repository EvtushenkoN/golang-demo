package dice

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	MaxCount      = 100  // dice per roll
	MinSides      = 2    // a d1 would explode forever
	MaxSides      = 1000 // sanity limit
	MaxExplosions = 100  // cap on chained explosions per roll
)

// Spec describes a roll. Zero values of optional fields mean "off".
type Spec struct {
	Count      int  // number of dice
	Sides      int  // sides per die
	DropLowest int  // drop this many lowest dice (0 = none)
	Explode    bool // max value adds one more die; extra dice can explode too
}

// Fixed modifier order: NdM[dlK][x]. Regex checks syntax only; limits are checked by Validate.
var diceRegex = regexp.MustCompile(`^(\d{1,3})[dд](\d{1,4})(?:dl(\d{1,3}))?(x)?$`)

// Validate checks the spec against the rules. Roll calls it too,
// so a Spec built by hand (not via Parse) is checked as well.
func (s Spec) Validate() error {
	var errs []error
	if s.Count < 1 || s.Count > MaxCount {
		errs = append(errs, fmt.Errorf("count must be 1..%d, got %d", MaxCount, s.Count))
	}
	if s.Sides < MinSides || s.Sides > MaxSides {
		errs = append(errs, fmt.Errorf("sides must be %d..%d, got %d", MinSides, MaxSides, s.Sides))
	}
	// Limit is relative to the original Count, so it can be checked before rolling.
	if s.DropLowest < 0 || s.DropLowest >= s.Count {
		errs = append(errs, fmt.Errorf("drop lowest must be 0..count-1, got %d", s.DropLowest))
	}
	return errors.Join(errs...)
}

// Result holds every die rolled. Dropped and Exploded contain
// indexes into Rolled, in ascending order.
type Result struct {
	Rolled   []int // all values, including extra dice from explosions
	Dropped  []int // indexes of dropped dice
	Exploded []int // indexes of dice that exploded
}

// IsDropped reports whether the die at index i was dropped.
func (r Result) IsDropped(i int) bool { return slices.Contains(r.Dropped, i) }

// IsExploded reports whether the die at index i exploded.
func (r Result) IsExploded(i int) bool { return slices.Contains(r.Exploded, i) }

// Total sums all dice that were not dropped.
func (r Result) Total() int {
	sum := 0
	for i, v := range r.Rolled {
		if !r.IsDropped(i) {
			sum += v
		}
	}
	return sum
}

// Reports number of successes (Shadowrun) rolled.
func (r Result) Successes() int {
	succ := 0
	for i, v := range r.Rolled {
		if !r.IsDropped(i) && r.Rolled[i] > 4 {
			succ++
		}
	}
	return succ
}


// Roll executes the spec. Order of operations: roll, explode, drop.
func Roll(spec Spec) (Result, error) {
	return roll(spec, rand.IntN)
}

// roll takes the random source as a parameter so tests can make it deterministic.
// intN(n) must return a value in [0, n).
func roll(spec Spec, intN func(int) int) (Result, error) {
	if err := spec.Validate(); err != nil {
		return Result{}, err
	}
	r := Result{Rolled: rollDice(spec.Count, spec.Sides, intN)}
	if spec.Explode {
		r = explode(r, spec.Sides, intN)
	}
	if spec.DropLowest > 0 {
		r = dropLowest(r, spec.DropLowest)
	}
	return r, nil
}

func rollDice(count, sides int, intN func(int) int) []int {
	rolls := make([]int, count)
	for i := range rolls {
		rolls[i] = intN(sides) + 1
	}
	return rolls
}

// explode walks Rolled while it grows: every max-value die (including
// extra ones) adds a new die, up to MaxExplosions per roll. Hitting the
// cap just stops further explosions; it is not an error.
func explode(r Result, sides int, intN func(int) int) Result {
	for i := 0; i < len(r.Rolled) && len(r.Exploded) < MaxExplosions; i++ {
		if r.Rolled[i] == sides {
			r.Exploded = append(r.Exploded, i)
			r.Rolled = append(r.Rolled, intN(sides)+1)
		}
	}
	return r
}

func dropLowest(r Result, n int) Result {
	idx := make([]int, len(r.Rolled))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int {
		return cmp.Compare(r.Rolled[a], r.Rolled[b])
	})
	r.Dropped = idx[:n]
	slices.Sort(r.Dropped)
	return r
}

// Parse turns notation like "4d6dl1x" into a validated Spec.
func Parse(notation string) (Spec, error) {
	notation = strings.ToLower(strings.TrimSpace(notation))

	m := diceRegex.FindStringSubmatch(notation)
	if m == nil {
		return Spec{}, fmt.Errorf("invalid dice notation: %q", notation)
	}

	// Regex guarantees 1-4 digits, so Atoi cannot fail on these groups.
	count, _ := strconv.Atoi(m[1])
	sides, _ := strconv.Atoi(m[2])

	spec := Spec{
		Count:   count,
		Sides:   sides,
		Explode: m[4] != "",
	}
	if m[3] != "" { // "dl" part is optional
		spec.DropLowest, _ = strconv.Atoi(m[3])
	}

	if err := spec.Validate(); err != nil {
		return Spec{}, err
	}
	return spec, nil
}
