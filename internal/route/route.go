// Package route decides which AWS compute backend an OOD job spec should be
// dispatched to, based on signals in the spec. The decision is pure (no AWS,
// no I/O) so it is fully unit-testable; the router command shells out to the
// chosen backend's adapter binary.
package route

// Backend names — these match the adapter-binary suffixes the router shells out
// to (ood-<backend>-adapter) and the ID prefixes it returns.
const (
	BackendBatch             = "batch"
	BackendOmics             = "omics"
	BackendStepFunctions     = "stepfunctions"
	BackendEMR               = "emr"
	BackendSageMakerTraining = "sagemaker-training"
	BackendFargate           = "fargate"
)

// Rule is one routing rule: if Match(spec) is true, route to Backend.
type Rule struct {
	Backend string
	Match   func(spec map[string]any) bool
}

// Policy is an ordered list of rules plus the default backend used when none match.
type Policy struct {
	Rules   []Rule
	Default string
}

// has reports whether key is present and non-empty (string) / present (non-string).
func has(spec map[string]any, key string) bool {
	v, ok := spec[key]
	if !ok {
		return false
	}
	if s, isStr := v.(string); isStr {
		return s != ""
	}
	return v != nil
}

func str(spec map[string]any, key string) string {
	if s, ok := spec[key].(string); ok {
		return s
	}
	return ""
}

func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// DefaultPolicy is the built-in routing table from the roadmap (#6). Rules are
// evaluated in order; the first match wins.
func DefaultPolicy() Policy {
	return Policy{
		Default: BackendBatch,
		Rules: []Rule{
			{BackendOmics, func(s map[string]any) bool { return has(s, "workflow_id") }},
			{BackendStepFunctions, func(s map[string]any) bool { return has(s, "state_machine_arn") }},
			{BackendEMR, func(s map[string]any) bool {
				return hasSuffix(str(s, "entry_point"), ".py") || has(s, "spark_submit_parameters")
			}},
			{BackendSageMakerTraining, func(s map[string]any) bool {
				it := str(s, "instance_type")
				return has(s, "algorithm_image") && (hasPrefix(it, "ml.p") || hasPrefix(it, "ml.g"))
			}},
			{BackendFargate, func(s map[string]any) bool { return has(s, "task_definition") }},
		},
	}
}

// Decide returns the backend for a job spec. An explicit "adapter" field in the
// spec overrides all rules. Otherwise rules are evaluated in order; if none
// match, the policy default is used.
func Decide(spec map[string]any, policy Policy) string {
	if override := str(spec, "adapter"); override != "" {
		return override
	}
	for _, r := range policy.Rules {
		if r.Match(spec) {
			return r.Backend
		}
	}
	return policy.Default
}
