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

package locations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	location "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/location/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

// LocationsClient lists and gets synthetic locations.
type LocationsClient interface {
	ListLocations(ctx context.Context, opts synthetic.ListLocationsOptions) (coreapi.ListResponse, error)
	GetLocation(ctx context.Context, id string) (coreapi.Response, error)
}

// locationSummary is the subset of a list element needed to identify a location.
type locationSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// locationDetail is a public or private location as returned by GET /locations/{id}.
// It extends the resource model with the fields only public locations have.
type locationDetail struct {
	location.PrivateSyntheticLocation
	BrowserType    *string  `json:"browserType,omitempty"`
	BrowserVersion *string  `json:"browserVersion,omitempty"`
	Capabilities   []string `json:"capabilities,omitempty"`
	CloudPlatform  *string  `json:"cloudPlatform,omitempty"`
	IPs            []string `json:"ips,omitempty"`
	Stage          *string  `json:"stage,omitempty"`
}

// locationSchema is the computed schema of the dynatrace_synthetic_v2_location resource, extended by the ID, type and the fields only public locations have.
func locationSchema() map[string]*schema.Schema {
	s := hcl.SetComputedSchema(new(location.PrivateSyntheticLocation).Schema())
	s["id"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "The Dynatrace Location ID",
		Computed:    true,
	}
	s["type"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "The type of the location. Possible values: `CLUSTER`, `PRIVATE`, `PUBLIC`",
		Computed:    true,
	}
	s["browser_type"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The type of the browser the location is using to execute browser monitors",
		Computed:    true,
	}
	s["browser_version"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The version of the browser the location is using to execute browser monitors",
		Computed:    true,
	}
	s["capabilities"] = &schema.Schema{
		Type:        schema.TypeList,
		Description: "Public location property. A list of location capabilities",
		Computed:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	}
	s["cloud_platform"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The cloud provider where the location is hosted. Possible values: `ALIBABA`, `AMAZON_EC2`, `AZURE`, `DYNATRACE_CLOUD`, `GOOGLE_CLOUD`, `INTEROUTE`, `OTHER`, `UNDEFINED`",
		Computed:    true,
	}
	s["ips"] = &schema.Schema{
		Type:        schema.TypeList,
		Description: "Public location property. The list of IP addresses assigned to the location",
		Computed:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	}
	s["stage"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The stage of the location. Possible values: `BETA`, `COMING_SOON`, `DELETED`, `GA`",
		Computed:    true,
	}
	return s
}

func (me *locationDetail) MarshalHCL(properties hcl.Properties) error {
	if err := me.PrivateSyntheticLocation.MarshalHCL(properties); err != nil {
		return err
	}
	return properties.EncodeAll(map[string]any{
		"id":              me.ID,
		"type":            string(me.Type),
		"browser_type":    me.BrowserType,
		"browser_version": me.BrowserVersion,
		"capabilities":    me.Capabilities,
		"cloud_platform":  me.CloudPlatform,
		"ips":             me.IPs,
		"stage":           me.Stage,
	})
}

// getLocation fetches the location with the given ID and returns its HCL properties.
func getLocation(ctx context.Context, client LocationsClient, id string) (hcl.Properties, error) {
	response, err := client.GetLocation(ctx, id)
	if err != nil {
		if apiErr, ok := errors.AsType[coreapi.APIError](err); ok && apiErr.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("no synthetic location found with id %q", id)
		}
		return nil, err
	}

	var detail locationDetail
	if err := json.Unmarshal(response.Data, &detail); err != nil {
		return nil, err
	}

	properties := hcl.Properties{}
	if err := detail.MarshalHCL(properties); err != nil {
		return nil, err
	}
	return properties, nil
}

// listLocations lists the locations matching the given options and returns their summaries.
func listLocations(ctx context.Context, client LocationsClient, opts synthetic.ListLocationsOptions) ([]locationSummary, error) {
	response, err := client.ListLocations(ctx, opts)
	if err != nil {
		return nil, err
	}

	summaries := make([]locationSummary, 0, len(response.Objects))
	for _, object := range response.Objects {
		var summary locationSummary
		if err := json.Unmarshal(object, &summary); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}
