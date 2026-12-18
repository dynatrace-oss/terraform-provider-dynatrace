/**
* @license
* Copyright 2026 Dynatrace LLC
*
* Licensed under the Apache License, Version 2.0 (the "License");
* you may not use this file except in compliance with the License.
* You may obtain a copy of the License at
*
*     http://www.apache.org/licenses/LICENSE-2.0
*
* Unless required by applicable law or agreed to in writing, software
* distributed under the License is distributed on an "AS IS" BASIS,
* WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
* See the License for the specific language governing permissions and
* limitations under the License.
 */

package settings

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Constraints []*Constraint

func (me *Constraints) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"constraint": {
			Type:        schema.TypeSet,
			Description: "The network availability monitor constraint",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(Constraint).Schema()},
		},
	}
}

func (me Constraints) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("constraint", me)
}

func (me *Constraints) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("constraint", me); err != nil {
		return err
	}

	*me = hcl.FilterEmpty(*me, Constraint{})
	return nil
}

type Constraint struct {
	Properties map[string]string `json:"properties"` // Key/value pairs of constraint properties, most constraint types use `operator` and `value`
	Type       string            `json:"type"`       // Constraint type, allowed values depend on the step or request context
}

func (me *Constraint) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"properties": {
			Type:        schema.TypeMap,
			Description: "Key/value pairs of constraint properties. Most constraint types use the keys `operator` and `value`. Some protocol-specific constraints use additional keys, for example `DNS_STATUS_CODE` can use `status`",
			Required:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Constraint type. Allowed values depend on the step or request context. Step constraints: `SUCCESS_RATE_PERCENT`. Request configuration constraints are specific to the request type, for example `ICMP_SUCCESS_RATE_PERCENT` (ICMP) and `DNS_STATUS_CODE` (DNS)",
			Required:    true,
		},
	}
}

func (me Constraint) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"properties": me.Properties,
		"type":       me.Type,
	})
}

func (me *Constraint) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"properties": &me.Properties,
		"type":       &me.Type,
	})
}
