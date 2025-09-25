package virtualmachine

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	kubevirtapiv1 "kubevirt.io/api/core/v1"
)

func PreferenceMatcherFields() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type:        schema.TypeString,
			Description: "Kind specifies which preference resource is referenced.",
			Optional:    true,
		},
		"kind": {
			Type:        schema.TypeString,
			Description: "Name is the name of the VirtualMachinePreference or VirtualMachineClusterPreference.",
			Optional:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"VirtualMachinePreference",
				"VirtualMachineClusterPreference",
			}, false),
		},
		"revision_name": {
			Type:        schema.TypeString,
			Description: "RevisionName specifies a ControllerRevision containing a specific copy of the VirtualMachinePreference or VirtualMachineClusterPreference to be used.",
			Optional:    true,
		},
		"infer_from_volume": {
			Type:        schema.TypeString,
			Description: "InferFromVolume lists the name of a volume that should be used to infer or discover the preference to be used through known annotations on the underlying resource.",
			Optional:    true,
		},
		"infer_from_volume_failure_policy": {
			Type:        schema.TypeString,
			Description: "InferFromVolumeFailurePolicy controls what should happen on failure when preference the instancetype.",
			Optional:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"RejectInferFromVolumeFailure",
				"IgnoreInferFromVolumeFailure",
			}, false),
		},
	}
}

func preferenceMatcherSchema() *schema.Schema {
	fields := PreferenceMatcherFields()

	return &schema.Schema{
		Type:        schema.TypeList,
		Description: "Preference allows specifying the vmi preference.",
		Optional:    true,
		Elem: &schema.Resource{
			Schema: fields,
		},
	}

}

func expandPreferenceMatcher(preferences []interface{}) (*kubevirtapiv1.PreferenceMatcher, error) {
	result := make([]kubevirtapiv1.PreferenceMatcher, len(preferences))

	if len(preferences) == 0 || preferences[0] == nil {
		return nil, nil
	}

	for i, preference := range preferences {
		in := preference.(map[string]interface{})

		if v, ok := in["name"].(string); ok {
			result[i].Name = v
		}
		if v, ok := in["kind"].(string); ok {
			result[i].Kind = v
		}
		if v, ok := in["revision_name"].(string); ok {
			result[i].RevisionName = v
		}
		if v, ok := in["infer_from_volume"].(string); ok {
			result[i].InferFromVolume = v
		}
		if v, ok := in["infer_from_volume_failure_policy"].(string); ok {
			policy := kubevirtapiv1.InferFromVolumeFailurePolicy(v)
			result[i].InferFromVolumeFailurePolicy = &policy
		}
	}

	return &result[0], nil
}

func flattenPreferenceMatcher(in *kubevirtapiv1.PreferenceMatcher) []interface{} {
	if in == nil {
		return []interface{}{}
	}

	c := make(map[string]interface{})
	c["name"] = in.Name
	c["kind"] = in.Kind
	c["revision_name"] = in.RevisionName
	c["infer_from_volume"] = in.InferFromVolume
	if in.InferFromVolumeFailurePolicy != nil {
		c["infer_from_volume_failure_policy"] = string(*in.InferFromVolumeFailurePolicy)
	}

	return []interface{}{c}
}
