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

type Cookies []*Cookie

func (me *Cookies) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"cookie": {
			Type:        schema.TypeSet,
			Description: "A cookie sent with the requests of the monitor",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(Cookie).Schema()},
		},
	}
}

func (me Cookies) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("cookie", me)
}

func (me *Cookies) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("cookie", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, Cookie{})
	return nil
}

type Cookie struct {
	Domain string  `json:"domain"`         // Cookie domain
	Name   string  `json:"name"`           // Cookie name
	Path   *string `json:"path,omitempty"` // Cookie path
	Value  string  `json:"value"`          // Cookie value
}

func (me *Cookie) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"domain": {
			Type:        schema.TypeString,
			Description: "Cookie domain",
			Required:    true,
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Cookie name",
			Required:    true,
		},
		"path": {
			Type:        schema.TypeString,
			Description: "Cookie path",
			Optional:    true,
		},
		"value": {
			Type:        schema.TypeString,
			Description: "Cookie value",
			Required:    true,
		},
	}
}

func (me Cookie) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"domain": me.Domain,
		"name":   me.Name,
		"path":   me.Path,
		"value":  me.Value,
	})
}

func (me *Cookie) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"domain": &me.Domain,
		"name":   &me.Name,
		"path":   &me.Path,
		"value":  &me.Value,
	})
}
