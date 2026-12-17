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

type Headers []*Header

func (me *Headers) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"header": {
			Type:        schema.TypeSet,
			Description: "A header of the request",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(Header).Schema()},
		},
	}
}

func (me Headers) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("header", me)
}

func (me *Headers) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("header", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, Header{})
	return nil
}

type Header struct {
	Name  string `json:"name"`  // Name of the header
	Value string `json:"value"` // Value of the header
}

func (me *Header) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type:        schema.TypeString,
			Description: "Name of the header. The user agent is set with the header `User-Agent`",
			Required:    true,
		},
		"value": {
			Type:        schema.TypeString,
			Description: "Value of the header",
			Required:    true,
		},
	}
}

func (me Header) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"name":  me.Name,
		"value": me.Value,
	})
}

func (me *Header) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"name":  &me.Name,
		"value": &me.Value,
	})
}
