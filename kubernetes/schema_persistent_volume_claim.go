// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	corev1 "k8s.io/api/core/v1"
)

func persistentVolumeClaimFields() map[string]*schema.Schema {
	docPersistentVolumeClaim := corev1.PersistentVolumeClaim{}.SwaggerDoc()
	return map[string]*schema.Schema{
		"metadata": namespacedMetadataSchema("persistent volume claim", true),
		"spec": {
			Type:        schema.TypeList,
			Description: docPersistentVolumeClaim["spec"],
			Required:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: persistentVolumeClaimSpecFields(),
			},
		},
	}
}

func persistentVolumeClaimSpecFields() map[string]*schema.Schema {
	docPersistentVolumeClaimSpec := corev1.PersistentVolumeClaimSpec{}.SwaggerDoc()
	docTypedLocalObjectReference := corev1.TypedLocalObjectReference{}.SwaggerDoc()
	docTypedObjectReference := corev1.TypedObjectReference{}.SwaggerDoc()
	docVolumeResourceRequirements := corev1.VolumeResourceRequirements{}.SwaggerDoc()
	return map[string]*schema.Schema{
		"access_modes": {
			Type:        schema.TypeSet,
			Description: docPersistentVolumeClaimSpec["accessModes"],
			Required:    true,
			ForceNew:    true,
			Elem: &schema.Schema{
				Type: schema.TypeString,
				ValidateFunc: validation.StringInSlice([]string{
					"ReadWriteOnce",
					"ReadOnlyMany",
					"ReadWriteMany",
					"ReadWriteOncePod",
				}, false),
			},
			Set: schema.HashString,
		},
		"data_source": {
			Type:        schema.TypeList,
			Description: docPersistentVolumeClaimSpec["dataSource"],
			Optional:    true,
			ForceNew:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"api_group": {
						Type:        schema.TypeString,
						Description: docTypedLocalObjectReference["apiGroup"],
						Optional:    true,
					},
					"kind": {
						Type:        schema.TypeString,
						Description: docTypedLocalObjectReference["kind"],
						Required:    true,
					},
					"name": {
						Type:        schema.TypeString,
						Description: docTypedLocalObjectReference["name"],
						Required:    true,
					},
				},
			},
		},
		"data_source_ref": {
			Type:        schema.TypeList,
			Description: docPersistentVolumeClaimSpec["dataSourceRef"],
			Optional:    true,
			ForceNew:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"api_group": {
						Type:        schema.TypeString,
						Description: docTypedObjectReference["apiGroup"],
						Optional:    true,
					},
					"kind": {
						Type:        schema.TypeString,
						Description: docTypedObjectReference["kind"],
						Required:    true,
					},
					"name": {
						Type:        schema.TypeString,
						Description: docTypedObjectReference["name"],
						Required:    true,
					},
					"namespace": {
						Type:        schema.TypeString,
						Description: docTypedObjectReference["namespace"],
						Optional:    true,
					},
				},
			},
		},
		"resources": {
			Type:        schema.TypeList,
			Description: docPersistentVolumeClaimSpec["resources"],
			Required:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"limits": {
						Type:             schema.TypeMap,
						Description:      docVolumeResourceRequirements["limits"],
						Optional:         true,
						ForceNew:         true,
						DiffSuppressFunc: suppressEquivalentResourceQuantity,
					},
					// This is the only field the API will allow modifying in-place, so ForceNew is not used.
					"requests": {
						Type:             schema.TypeMap,
						Description:      docVolumeResourceRequirements["requests"],
						Optional:         true,
						DiffSuppressFunc: suppressEquivalentResourceQuantity,
					},
				},
			},
		},
		"selector": {
			Type:        schema.TypeList,
			Description: docPersistentVolumeClaimSpec["selector"],
			Optional:    true,
			ForceNew:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: labelSelectorFields(false),
			},
		},
		"volume_name": {
			Type:        schema.TypeString,
			Description: docPersistentVolumeClaimSpec["volumeName"],
			Optional:    true,
			ForceNew:    true,
			Computed:    true,
		},
		"storage_class_name": {
			Type:        schema.TypeString,
			Description: docPersistentVolumeClaimSpec["storageClassName"],
			Optional:    true,
			Computed:    true,
			ForceNew:    true,
		},
		"volume_mode": {
			Type:        schema.TypeString,
			Description: docPersistentVolumeClaimSpec["volumeMode"],
			Optional:    true,
			Computed:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(corev1.PersistentVolumeBlock),
				string(corev1.PersistentVolumeFilesystem),
			}, false),
		},
	}
}
