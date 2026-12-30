package config

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/resource"

	cluster "github.com/wildbitca/provider-upjet-bunnynet/apis/cluster/cdn/v1alpha1"
	namespaced "github.com/wildbitca/provider-upjet-bunnynet/apis/namespaced/cdn/v1alpha1"
)

func TestCDNSecretFields(t *testing.T) {
	for _, mr := range []resource.Terraformed{&cluster.Pullzone{}, &namespaced.Pullzone{}, &cluster.Edgerule{}, &namespaced.Edgerule{}} {
		state := []byte(`{"origin":{"url":"private-value"}}`)
		refs := map[string]string{"origin.url": "origin.urlSecretRef"}
		if mr.GetTerraformResourceType() == "bunnynet_pullzone_edgerule" {
			state = []byte(`{"action_parameter2":"private-value","actions":[{},{"parameter2":"private-value"}]}`)
			refs = map[string]string{
				"action_parameter2":     "actionParameter2SecretRef",
				"actions[*].parameter2": "actions[*].parameter2SecretRef",
			}
		}
		mapping := mr.GetConnectionDetailsMapping()
		for tf, ref := range refs {
			if mapping[tf] != ref {
				t.Errorf("%T maps %s to %q, want %q", mr, tf, mapping[tf], ref)
			}
		}
		var attrs map[string]any
		if err := json.Unmarshal(state, &attrs); err != nil {
			t.Fatal(err)
		}
		if err := mr.SetObservation(attrs); err != nil {
			t.Fatal(err)
		}
		if _, err := mr.LateInitialize(state); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(mr)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("private-value")) {
			t.Errorf("%T exposed sensitive state in the managed resource", mr)
		}
	}
}

type testSecretClient struct{ resource.SecretClient }

func (testSecretClient) GetSecretValue(_ context.Context, sel xpv2.SecretKeySelector) ([]byte, error) {
	return []byte(sel.Namespace + "/" + sel.Name + "/" + sel.Key), nil
}

func TestMixedActions(t *testing.T) {
	mr := &namespaced.Edgerule{}
	if err := json.Unmarshal([]byte(`{"metadata":{"namespace":"cdn"},"spec":{"forProvider":{"actions":[
		{"type":"ForceSSL"},
		{"type":"SetRequestHeader","parameter1":"X-Test","parameter2SecretRef":{"name":"test","key":"header"}}
	]}}}`), mr); err != nil {
		t.Fatal(err)
	}
	params, err := mr.GetParameters()
	if err != nil {
		t.Fatal(err)
	}
	cfg := GetProviderNamespaced().Resources[mr.GetTerraformResourceType()]
	params, err = cfg.ApplyTFConversions(params, ujconfig.ToTerraform)
	if err != nil {
		t.Fatal(err)
	}
	if err := resource.GetSensitiveParameters(t.Context(), testSecretClient{}, mr, params, mr.GetConnectionDetailsMapping()); err != nil {
		t.Fatal(err)
	}
	actions := params["actions"].([]any)
	first, second := actions[0].(map[string]any), actions[1].(map[string]any)
	if v, ok := first["parameter2"]; !ok || v != nil || len(first) != 4 {
		t.Error("action without a value must send an explicit null parameter2")
	}
	if second["parameter2"] != "cdn/test/header" || second["parameter1"] != "X-Test" || len(second) != 4 {
		t.Error("header must use the selected Secret value and omit the selector")
	}
}
