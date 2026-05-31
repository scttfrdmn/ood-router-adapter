package route

import (
	"encoding/json"
	"fmt"
	"os"
)

// filePolicy is the on-disk policy format (JSON): an ordered list of
// {backend, when} rules plus a default. `when` names a single spec field that
// must be present (non-empty) for the rule to fire — a deliberately simple,
// declarative override for operators who want to retarget routing without code.
// For richer matching, the built-in DefaultPolicy() is the reference.
type filePolicy struct {
	Default string `json:"default"`
	Rules   []struct {
		Backend string `json:"backend"`
		When    string `json:"when"` // spec field that must be present
	} `json:"rules"`
}

// LoadPolicy reads a JSON policy file and converts it to a Policy whose rules
// fire on presence of the named field. An empty path returns DefaultPolicy().
func LoadPolicy(path string) (Policy, error) {
	if path == "" {
		return DefaultPolicy(), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, fmt.Errorf("read policy %s: %w", path, err)
	}
	var fp filePolicy
	if err := json.Unmarshal(b, &fp); err != nil {
		return Policy{}, fmt.Errorf("parse policy %s: %w", path, err)
	}
	if fp.Default == "" {
		return Policy{}, fmt.Errorf("policy %s: missing \"default\" backend", path)
	}
	p := Policy{Default: fp.Default}
	for _, r := range fp.Rules {
		if r.Backend == "" || r.When == "" {
			return Policy{}, fmt.Errorf("policy %s: each rule needs \"backend\" and \"when\"", path)
		}
		field := r.When
		p.Rules = append(p.Rules, Rule{
			Backend: r.Backend,
			Match:   func(s map[string]any) bool { return has(s, field) },
		})
	}
	return p, nil
}
