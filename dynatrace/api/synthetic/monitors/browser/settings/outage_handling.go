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
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// OutageHandling extends the common settings by `retryOnError`, which only browser monitors support
type OutageHandling struct {
	common.OutageHandling
	RetryOnError *bool `json:"retryOnError,omitempty"` // If true, execution retry will take place in case the monitor fails
}

func (me *OutageHandling) Schema() map[string]*schema.Schema {
	result := new(common.OutageHandling).Schema()
	result["retry_on_error"] = &schema.Schema{
		Type:        schema.TypeBool,
		Description: "If `true`, execution retry will take place in case the monitor fails",
		Optional:    true,
		Computed:    true,
	}
	return result
}

func (me *OutageHandling) MarshalHCL(properties hcl.Properties) error {
	if err := me.OutageHandling.MarshalHCL(properties); err != nil {
		return err
	}
	return properties.Encode("retry_on_error", me.RetryOnError)
}

func (me *OutageHandling) UnmarshalHCL(decoder hcl.Decoder) error {
	common.DecodeOptionalBool(decoder, "retry_on_error", &me.RetryOnError)
	return me.OutageHandling.UnmarshalHCL(decoder)
}
