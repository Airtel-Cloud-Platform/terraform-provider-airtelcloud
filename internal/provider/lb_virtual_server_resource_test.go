package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestLBVirtualServerMonitorNameMissing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		redirect types.Bool
		monitor  types.String
		want     bool
	}{
		{name: "literal monitor", redirect: types.BoolNull(), monitor: types.StringValue("http-monitor"), want: false},
		{name: "variable monitor", redirect: types.BoolNull(), monitor: types.StringUnknown(), want: false},
		{name: "missing monitor", redirect: types.BoolNull(), monitor: types.StringNull(), want: true},
		{name: "empty monitor", redirect: types.BoolValue(false), monitor: types.StringValue(""), want: true},
		{name: "redirect on", redirect: types.BoolValue(true), monitor: types.StringNull(), want: false},
		{name: "redirect from variable", redirect: types.BoolUnknown(), monitor: types.StringNull(), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := lbVirtualServerMonitorNameMissing(tt.redirect, tt.monitor); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
