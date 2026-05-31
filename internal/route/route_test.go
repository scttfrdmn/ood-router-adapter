package route

import "testing"

func TestDecide(t *testing.T) {
	p := DefaultPolicy()
	tests := []struct {
		name string
		spec map[string]any
		want string
	}{
		{"workflow_id -> omics", map[string]any{"workflow_id": "wf-1"}, BackendOmics},
		{"state_machine_arn -> stepfunctions", map[string]any{"state_machine_arn": "arn:aws:states:::sm/x"}, BackendStepFunctions},
		{"entry_point .py -> emr", map[string]any{"entry_point": "job.py"}, BackendEMR},
		{"spark params -> emr", map[string]any{"spark_submit_parameters": "--conf x"}, BackendEMR},
		{"algorithm_image + ml.p -> sagemaker-training", map[string]any{"algorithm_image": "img", "instance_type": "ml.p4d.24xlarge"}, BackendSageMakerTraining},
		{"algorithm_image + ml.g -> sagemaker-training", map[string]any{"algorithm_image": "img", "instance_type": "ml.g5.xlarge"}, BackendSageMakerTraining},
		{"algorithm_image + ml.c -> NOT sagemaker (falls through to default)", map[string]any{"algorithm_image": "img", "instance_type": "ml.c5.xlarge"}, BackendBatch},
		{"task_definition -> fargate", map[string]any{"task_definition": "td:1"}, BackendFargate},
		{"empty -> default batch", map[string]any{}, BackendBatch},
		{"unknown fields -> default batch", map[string]any{"foo": "bar"}, BackendBatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decide(tt.spec, p); got != tt.want {
				t.Errorf("Decide(%v) = %q, want %q", tt.spec, got, tt.want)
			}
		})
	}
}

func TestDecideExplicitOverride(t *testing.T) {
	p := DefaultPolicy()
	// explicit adapter wins even when other signals would route elsewhere
	spec := map[string]any{"adapter": "fargate", "workflow_id": "wf-1"}
	if got := Decide(spec, p); got != "fargate" {
		t.Errorf("explicit override = %q, want fargate", got)
	}
}

func TestDecideRuleOrder(t *testing.T) {
	p := DefaultPolicy()
	// workflow_id (rule 1) wins over state_machine_arn (rule 2) when both present
	spec := map[string]any{"workflow_id": "wf-1", "state_machine_arn": "arn:..."}
	if got := Decide(spec, p); got != BackendOmics {
		t.Errorf("rule order: got %q, want omics (first match wins)", got)
	}
}

func TestDecideEmptyStringNotPresent(t *testing.T) {
	p := DefaultPolicy()
	// an empty-string field must not count as present
	if got := Decide(map[string]any{"workflow_id": ""}, p); got != BackendBatch {
		t.Errorf("empty workflow_id should fall through to default, got %q", got)
	}
}
