package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// An unset cron_schedule must not be sent: serviceInstanceUpdate otherwise
// always carries "cronSchedule": null for services that never use one.
func TestBuildServiceInstanceInputOmitsUnsetCronSchedule(t *testing.T) {
	payload, err := json.Marshal(buildServiceInstanceInput(&ServiceResourceModel{}, nil))
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}

	if _, sent := fields["cronSchedule"]; sent {
		t.Fatalf("cronSchedule sent for an unset cron_schedule: %s", payload)
	}
}

func TestBuildServiceInstanceInputSendsCronSchedule(t *testing.T) {
	input := buildServiceInstanceInput(&ServiceResourceModel{CronSchedule: types.StringValue("0 * * * *")}, nil)

	if input.CronSchedule == nil || *input.CronSchedule != "0 * * * *" {
		t.Fatalf("cronSchedule = %v, want the configured schedule", input.CronSchedule)
	}
}
