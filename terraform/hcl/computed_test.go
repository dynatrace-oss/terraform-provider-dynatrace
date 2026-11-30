//go:build unit

/*
 * @license
 * Copyright 2026 Dynatrace LLC
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package hcl_test

import (
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

// assertComputed asserts that the given schema item is in the expected "computed" state.
func assertComputed(t *testing.T, name string, item *schema.Schema) {
	t.Helper()
	assert.True(t, item.Computed, "%s: expected Computed to be true", name)
	assert.False(t, item.Optional, "%s: expected Optional to be false", name)
	assert.False(t, item.Required, "%s: expected Required to be false", name)
	assert.Zero(t, item.MinItems, "%s: expected MinItems to be 0", name)
	assert.Zero(t, item.MaxItems, "%s: expected MaxItems to be 0", name)
	assert.Nil(t, item.ValidateFunc, "%s: expected ValidateFunc to be nil", name)
	assert.Nil(t, item.ValidateDiagFunc, "%s: expected ValidateDiagFunc to be nil", name)
	assert.Nil(t, item.DiffSuppressFunc, "%s: expected DiffSuppressFunc to be nil", name)
	assert.Nil(t, item.Default, "%s: expected Default to be nil", name)
}

func TestSetComputedSchema_SetsTopLevelItemsComputed(t *testing.T) {
	in := map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Required: true,
		},
		"count": {
			Type:     schema.TypeInt,
			Optional: true,
			MinItems: 1,
			MaxItems: 5,
		},
		"reference": {
			Type:             schema.TypeString,
			Optional:         true,
			DiffSuppressFunc: func(_, _, _ string, _ *schema.ResourceData) bool { return true },
		},
	}

	out := hcl.SetComputedSchema(in)

	for name, item := range out {
		assertComputed(t, name, item)
	}
}

func TestSetComputedSchema_RemovesCrossAttributeConstraints(t *testing.T) {
	in := map[string]*schema.Schema{
		"first": {
			Type:          schema.TypeString,
			Optional:      true,
			ConflictsWith: []string{"second"},
			RequiredWith:  []string{"second"},
			ExactlyOneOf:  []string{"first", "second"},
			AtLeastOneOf:  []string{"first", "second"},
		},
		"second": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}

	out := hcl.SetComputedSchema(in)

	first := out["first"]
	assert.Nil(t, first.ConflictsWith)
	assert.Nil(t, first.RequiredWith)
	assert.Nil(t, first.ExactlyOneOf)
	assert.Nil(t, first.AtLeastOneOf)
}

func TestSetComputedSchema_RemovesSensitiveTopLevelItems(t *testing.T) {
	in := map[string]*schema.Schema{
		"name":     {Type: schema.TypeString, Optional: true},
		"password": {Type: schema.TypeString, Optional: true, Sensitive: true},
	}

	out := hcl.SetComputedSchema(in)

	assert.Contains(t, out, "name")
	assert.NotContains(t, out, "password")
}

func TestSetComputedSchema_RemovesSensitiveNestedItems(t *testing.T) {
	in := map[string]*schema.Schema{
		"block": {
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"name":  {Type: schema.TypeString, Optional: true},
					"token": {Type: schema.TypeString, Optional: true, Sensitive: true},
				},
			},
		},
	}

	out := hcl.SetComputedSchema(in)

	nested := out["block"].Elem.(*schema.Resource).Schema
	assert.Contains(t, nested, "name")
	assert.NotContains(t, nested, "token")
}

func TestSetComputedSchema_ReturnsSameMap(t *testing.T) {
	in := map[string]*schema.Schema{
		"name": {Type: schema.TypeString, Required: true},
	}

	out := hcl.SetComputedSchema(in)

	// SetComputedSchema mutates and returns the provided map.
	assert.Len(t, out, len(in))
	assert.Same(t, in["name"], out["name"], "expected the schema items to be mutated in place")
}

func TestSetComputedSchema_RecursesIntoNestedResource(t *testing.T) {
	in := map[string]*schema.Schema{
		"block": {
			Type:     schema.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"inner": {
						Type:     schema.TypeString,
						Required: true,
					},
				},
			},
		},
	}

	out := hcl.SetComputedSchema(in)

	block := out["block"]
	assertComputed(t, "block", block)

	nested, ok := block.Elem.(*schema.Resource)
	assert.True(t, ok, "expected nested Elem to remain a *schema.Resource")
	assertComputed(t, "block.inner", nested.Schema["inner"])
}

func TestSetComputedSchema_RecursesIntoDeeplyNestedResource(t *testing.T) {
	in := map[string]*schema.Schema{
		"outer": {
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"middle": {
						Type:     schema.TypeList,
						Required: true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"leaf": {
									Type:     schema.TypeBool,
									Optional: true,
								},
							},
						},
					},
				},
			},
		},
	}

	out := hcl.SetComputedSchema(in)

	outer := out["outer"].Elem.(*schema.Resource)
	middle := outer.Schema["middle"]
	assertComputed(t, "outer.middle", middle)

	leaf := middle.Elem.(*schema.Resource).Schema["leaf"]
	assertComputed(t, "outer.middle.leaf", leaf)
}

func TestSetComputedSchema_LeavesNonResourceElemUntouched(t *testing.T) {
	elem := &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
		MaxItems: 3,
	}
	in := map[string]*schema.Schema{
		"tags": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem:     elem,
		},
	}

	out := hcl.SetComputedSchema(in)

	// The top-level item is made computed...
	assertComputed(t, "tags", out["tags"])

	// ...but a plain *schema.Schema Elem is not recursed into.
	assert.Same(t, elem, out["tags"].Elem, "expected the Elem pointer to be preserved")
	assert.False(t, elem.Computed, "expected non-resource Elem to remain unchanged")
	assert.True(t, elem.Required, "expected non-resource Elem Required to remain true")
}

func TestSetComputedSchema_EmptySchema(t *testing.T) {
	in := map[string]*schema.Schema{}

	out := hcl.SetComputedSchema(in)

	assert.Empty(t, out, "expected an empty schema to remain empty")
}

func TestRemoveSecretValues_RemovesTopLevelPlaceholders(t *testing.T) {
	properties := hcl.Properties{
		"name":     "my-name",
		"password": hcl.SecretValue,
		"token":    hcl.SecretValueExact,
	}

	hcl.RemoveSecretValues(properties)

	assert.Equal(t, hcl.Properties{"name": "my-name"}, properties)
}

func TestRemoveSecretValues_RemovesPlaceholdersInNestedBlocks(t *testing.T) {
	properties := hcl.Properties{
		"external": []any{hcl.Properties{
			"vault_url":                       "https://vault.example.com",
			"location_for_synchronization_id": hcl.SecretValue,
		}},
	}

	hcl.RemoveSecretValues(properties)

	assert.Equal(t, hcl.Properties{
		"external": []any{hcl.Properties{"vault_url": "https://vault.example.com"}},
	}, properties)
}
