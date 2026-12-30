package music

import (
	"fmt"
	"fretless/internal/domain"
	"slices"
)

// Catalog holds immutable static music definitions for Fretless.
type Catalog struct {
	scales     []ScaleDefinition
	tunings    []Tuning
	strategies []PositionStrategy
}

// NewDefaultCatalog constructs a Catalog populated with the initial scales, tunings, and strategies.
func NewDefaultCatalog() *Catalog {
	return &Catalog{
		scales:  defaultScales(),
		tunings: defaultTunings(),
		strategies: []PositionStrategy{
			pentatonic5PosStrategy{},
			cagedStrategy{},
			threeNPSStrategy{},
		},
	}
}

// ListScales returns defensive copies of all scale definitions.
func (c *Catalog) ListScales() []ScaleDefinition {
	out := make([]ScaleDefinition, len(c.scales))
	for i, s := range c.scales {
		out[i] = cloneScaleDefinition(s)
	}

	return out
}

// GetScale returns a copy of the scale definition matching id.
func (c *Catalog) GetScale(id string) (ScaleDefinition, error) {
	for _, s := range c.scales {
		if s.ID == id {
			return cloneScaleDefinition(s), nil
		}
	}

	return ScaleDefinition{}, fmt.Errorf("%w: scale %q", domain.ErrNotFound, id)
}

// ListTunings returns defensive copies of all tunings.
func (c *Catalog) ListTunings() []Tuning {
	out := make([]Tuning, len(c.tunings))
	for i, t := range c.tunings {
		out[i] = cloneTuning(t)
	}

	return out
}

// GetTuning returns a copy of the tuning matching id.
func (c *Catalog) GetTuning(id string) (Tuning, error) {
	for _, t := range c.tunings {
		if t.ID == id {
			return cloneTuning(t), nil
		}
	}

	return Tuning{}, fmt.Errorf("%w: tuning %q", domain.ErrNotFound, id)
}

// HasTuning reports whether a tuning with id exists in the catalog.
func (c *Catalog) HasTuning(id string) bool {
	for _, t := range c.tunings {
		if t.ID == id {
			return true
		}
	}

	return false
}

// ListTeachingSystems returns teaching systems compatible with scaleID.
func (c *Catalog) ListTeachingSystems(scaleID string) []TeachingSystem {
	var out []TeachingSystem
	for _, strategy := range c.strategies {
		sys := strategy.System()
		if scaleID == "" || slices.Contains(sys.CompatibleScaleIDs, scaleID) {
			out = append(out, cloneTeachingSystem(sys))
		}
	}

	return out
}

// GetStrategy returns the PositionStrategy matching id.
func (c *Catalog) GetStrategy(id string) (PositionStrategy, error) {
	for _, strategy := range c.strategies {
		if strategy.System().ID == id {
			return strategy, nil
		}
	}

	return nil, fmt.Errorf("%w: strategy %q", domain.ErrNotFound, id)
}

// InstantiateScale resolves a catalog scale definition in the given root key.
func (c *Catalog) InstantiateScale(scaleID string, root SpelledNote) (ScaleInstance, error) {
	def, err := c.GetScale(scaleID)
	if err != nil {
		return ScaleInstance{}, err
	}

	return instantiateScale(def, root)
}
