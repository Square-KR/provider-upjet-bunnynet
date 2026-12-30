package cdn

import (
	"maps"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/types/conversion/tfjson"
)

// Configure applies the same CDN secret and reference rules to both API scopes.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("bunnynet_pullzone", func(r *config.Resource) {
		r.ShortGroup = "cdn"
		config.GetSchema(r.TerraformResource, "origin.url").Sensitive = true
		normalizeExamples(r)
	})
	for _, name := range []string{
		"bunnynet_pullzone_access_list", "bunnynet_pullzone_edgerule",
		"bunnynet_pullzone_hostname", "bunnynet_pullzone_optimizer_class",
		"bunnynet_pullzone_ratelimit_rule", "bunnynet_pullzone_shield",
		"bunnynet_pullzone_waf_rule",
	} {
		p.AddResourceConfigurator(name, func(r *config.Resource) {
			r.ShortGroup = "cdn"
			r.References["pullzone"] = config.Reference{
				TerraformName: "bunnynet_pullzone",
			}
			normalizeExamples(r)
			// Bunny can return the first header value in either action representation.
			if r.Name == "bunnynet_pullzone_edgerule" {
				config.GetSchema(r.TerraformResource, "action_parameter2").Sensitive = true
				config.GetSchema(r.TerraformResource, "actions.parameter2").Sensitive = true
				r.TerraformConversions = append(r.TerraformConversions, actionParameters{})
			}
		})
	}
}

func normalizeExamples(r *config.Resource) {
	if r.MetaResource == nil {
		return
	}
	for i := range r.MetaResource.Examples {
		manifest := r.MetaResource.Examples[i].Paved.UnstructuredContent()
		unpackSingleBlocks(r, manifest)
		// Upstream examples refer to several zones, but only one is generated.
		if _, ok := manifest["pullzone"]; ok {
			manifest["pullzone"] = "${bunnynet_pullzone.example.id}"
		}
		switch r.Name {
		case "bunnynet_pullzone_edgerule":
			omitNullParameters(manifest["actions"])
			omitNullParameters(manifest["triggers"])
		case "bunnynet_pullzone_shield":
			// v0.20.2 still documents the obsolete Standard tier and DDoS mode.
			if manifest["tier"] == "Standard" {
				delete(manifest, "tier")
			}
			if ddos, ok := manifest["ddos"].(map[string]any); ok {
				delete(ddos, "mode")
			}
		}
	}
}

// Terraform expects null placeholders, but the CRD's optional strings reject null.
func omitNullParameters(value any) {
	items, _ := value.([]any)
	for _, item := range items {
		params, _ := item.(map[string]any)
		maps.DeleteFunc(params, func(_ string, v any) bool { return v == nil })
	}
}

// The HCL scraper wraps single blocks in arrays, but the CRD uses objects.
func unpackSingleBlocks(r *config.Resource, manifest map[string]any) {
	for field, value := range manifest {
		blocks, ok := value.([]any)
		if !ok || len(blocks) != 1 {
			continue
		}
		if schema := config.GetSchema(r.TerraformResource, field); schema != nil && schema.Type == tfjson.SchemaTypeObject {
			manifest[field] = blocks[0]
		}
	}
}

// Upjet serializes a secret selector inside Terraform object lists under its
// Go field name. Terraform requires every object key, even for actions that
// take no second parameter. Upjet resolves the Secret after this conversion.
type actionParameters struct{}

func (actionParameters) Convert(params map[string]any, _ *config.Resource, mode config.Mode) (map[string]any, error) {
	if mode == config.ToTerraform {
		actions, _ := params["actions"].([]any)
		for _, item := range actions {
			if action, ok := item.(map[string]any); ok {
				delete(action, "Parameter2SecretRef")
				if _, exists := action["parameter2"]; !exists {
					action["parameter2"] = nil
				}
			}
		}
	}
	return params, nil
}
