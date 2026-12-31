package frontier

import (
	"errors"
	"math/rand"
)

const (
	TierHot    int16 = 1
	TierNormal int16 = 2
	TierCold   int16 = 3
)

var ErrNoDueTier = errors.New("no tier has due pages")

type TierWeight struct {
	Tier   int16
	Weight int
}

var DefaultWeights = []TierWeight{
	{Tier: TierHot, Weight: 6},
	{Tier: TierNormal, Weight: 3},
	{Tier: TierCold, Weight: 1},
}

type Selector struct {
	weights []TierWeight
	rng     *rand.Rand
}

func NewSelector(rng *rand.Rand, weights ...TierWeight) *Selector {
	w := weights
	if len(w) == 0 {
		w = DefaultWeights
	}
	copied := make([]TierWeight, len(w))
	copy(copied, w)
	return &Selector{weights: copied, rng: rng}
}

func (s *Selector) PickTier(due map[int16]int) (int16, error) {
	var total int
	candidates := make([]TierWeight, 0, len(s.weights))
	for _, tw := range s.weights {
		if due[tw.Tier] > 0 && tw.Weight > 0 {
			candidates = append(candidates, tw)
			total += tw.Weight
		}
	}
	if len(candidates) == 0 || total == 0 {
		return 0, ErrNoDueTier
	}

	var roll int
	if s.rng != nil {
		roll = s.rng.Intn(total)
	}
	acc := 0
	for _, c := range candidates {
		acc += c.Weight
		if roll < acc {
			return c.Tier, nil
		}
	}
	return candidates[len(candidates)-1].Tier, nil
}