// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"errors"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

// Flatteners

func flattenPersistentVolumeClaimSpec(in corev1.PersistentVolumeClaimSpec, d *schema.ResourceData) []interface{} {
	att := make(map[string]interface{})
	att["access_modes"] = flattenPersistentVolumeAccessModes(in.AccessModes)
	att["resources"] = flattenResourceRequirements(in.Resources)
	/* If we supply schema.ResourceData, that means this is a bare spec and Kubernetes may
	 * have set data_source or data_source_ref. Ignore if user left unset.
	 * Else, it is a template in, e.g., a StatefulSet and the fields must have been user-set
	 */
	user_set_ds, user_set_dsr := true, true
	if d != nil {
		_, user_set_ds = d.GetOk("spec.0.data_source")
		_, user_set_dsr = d.GetOk("spec.0.data_source_ref")
	}
	if in.DataSource != nil && user_set_ds {
		att["data_source"] = flattenTypedLocalObjectReference(in.DataSource)
	}
	if in.DataSourceRef != nil && user_set_dsr {
		att["data_source_ref"] = flattenTypedObjectReference(in.DataSourceRef)
	}
	if in.Selector != nil {
		att["selector"] = flattenLabelSelector(in.Selector)
	}
	if in.VolumeName != "" {
		att["volume_name"] = in.VolumeName
	}
	if in.StorageClassName != nil {
		att["storage_class_name"] = *in.StorageClassName
	}
	if in.VolumeMode != nil {
		att["volume_mode"] = in.VolumeMode
	}
	return []interface{}{att}
}

func flattenResourceRequirements(in corev1.VolumeResourceRequirements) []interface{} {
	att := make(map[string]interface{})
	if len(in.Limits) > 0 {
		att["limits"] = flattenResourceList(in.Limits)
	}
	if len(in.Requests) > 0 {
		att["requests"] = flattenResourceList(in.Requests)
	}
	return []interface{}{att}
}

// Expanders

func expandPersistentVolumeClaim(p map[string]interface{}) (*corev1.PersistentVolumeClaim, error) {
	pvc := &corev1.PersistentVolumeClaim{}
	if len(p) == 0 {
		return pvc, nil
	}
	m, ok := p["metadata"].([]interface{})
	if !ok {
		return pvc, errors.New("persistent_volume_claim: failed to expand 'metadata'")
	}
	pvc.ObjectMeta = expandMetadata(m)
	s, ok := p["spec"].([]interface{})
	if !ok {
		return pvc, errors.New("persistent_volume_claim: failed to expand 'spec'")
	}
	spec, err := expandPersistentVolumeClaimSpec(s)
	if err != nil {
		return pvc, err
	}
	pvc.Spec = *spec
	return pvc, nil
}

func expandPersistentVolumeClaimSpec(l []interface{}) (*corev1.PersistentVolumeClaimSpec, error) {
	obj := &corev1.PersistentVolumeClaimSpec{}
	if len(l) == 0 || l[0] == nil {
		return obj, nil
	}
	in := l[0].(map[string]interface{})
	resourceRequirements, err := expandResourceRequirements(in["resources"].([]interface{}))
	if err != nil {
		return nil, err
	}
	if v, ok := in["data_source"].([]interface{}); ok && len(v) > 0 {
		dataSource, err := expandTypedLocalObjectReference(v)
		if err != nil {
			return nil, err
		}
		obj.DataSource = dataSource
	}
	if v, ok := in["data_source_ref"].([]interface{}); ok && len(v) > 0 {
		dataSourceRef, err := expandTypedObjectReference(v)
		if err != nil {
			return nil, err
		}
		obj.DataSourceRef = dataSourceRef
	}
	dataSourceRef, err := expandTypedObjectReference(in["data_source_ref"].([]interface{}))
	if err != nil {
		return nil, err
	}
	obj.AccessModes = expandPersistentVolumeAccessModes(in["access_modes"].(*schema.Set).List())
	obj.DataSourceRef = dataSourceRef
	obj.Resources = *resourceRequirements
	if v, ok := in["selector"].([]interface{}); ok && len(v) > 0 {
		obj.Selector = expandLabelSelector(v)
	}
	if v, ok := in["volume_name"].(string); ok {
		obj.VolumeName = v
	}
	if v, ok := in["storage_class_name"].(string); ok && v != "" {
		obj.StorageClassName = ptr.To(v)
	}
	if v, ok := in["volume_mode"].(string); ok && v != "" {
		obj.VolumeMode = ptr.To(corev1.PersistentVolumeMode(v))
	}
	return obj, nil
}

func expandResourceRequirements(l []interface{}) (*corev1.VolumeResourceRequirements, error) {
	obj := &corev1.VolumeResourceRequirements{}
	if len(l) == 0 || l[0] == nil {
		return obj, nil
	}
	in := l[0].(map[string]interface{})
	if v, ok := in["limits"].(map[string]interface{}); ok && len(v) > 0 {
		rl, err := expandMapToResourceList(v)
		if err != nil {
			return obj, err
		}
		obj.Limits = *rl
	}
	if v, ok := in["requests"].(map[string]interface{}); ok && len(v) > 0 {
		rq, err := expandMapToResourceList(v)
		if err != nil {
			return obj, err
		}
		obj.Requests = *rq
	}
	return obj, nil
}
