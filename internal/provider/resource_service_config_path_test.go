package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Removing config_path must clear it on Railway: a nil config file is omitted
// from the request, so Railway would keep reading a file the config dropped.
func TestClearRemovedConfigPath(t *testing.T) {
	removed := buildServiceInstanceInput(&ServiceResourceModel{}, nil)
	clearRemovedConfigPath(&ServiceResourceModel{}, &ServiceResourceModel{ConfigPath: types.StringValue("railway.json")}, &removed)

	if removed.RailwayConfigFile == nil || *removed.RailwayConfigFile != "" {
		t.Fatalf("removed config_path sent as %v, want empty string", removed.RailwayConfigFile)
	}

	unset := buildServiceInstanceInput(&ServiceResourceModel{}, nil)
	clearRemovedConfigPath(&ServiceResourceModel{}, &ServiceResourceModel{}, &unset)

	if unset.RailwayConfigFile != nil {
		t.Fatalf("unset config_path sent as %q, want omitted", *unset.RailwayConfigFile)
	}

	set := &ServiceResourceModel{ConfigPath: types.StringValue("railway.toml")}
	kept := buildServiceInstanceInput(set, nil)
	clearRemovedConfigPath(set, &ServiceResourceModel{ConfigPath: types.StringValue("railway.json")}, &kept)

	if kept.RailwayConfigFile == nil || *kept.RailwayConfigFile != "railway.toml" {
		t.Fatalf("set config_path sent as %v, want railway.toml", kept.RailwayConfigFile)
	}
}
