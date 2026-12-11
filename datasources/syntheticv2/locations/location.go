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

	location "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/location/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

// locationsClient lists and gets synthetic locations.
type locationsClient interface {
	ListLocations(ctx context.Context, opts synthetic.ListLocationsOptions) (coreapi.ListResponse, error)
	GetLocation(ctx context.Context, id string) (coreapi.Response, error)
}

// locationCollectionElement is a location as returned by GET /locations.
type locationCollectionElement struct {
	Capabilities               []string `json:"capabilities,omitempty"`
	CloudPlatform              *string  `json:"cloudPlatform,omitempty"`
	DeploymentType             *string  `json:"deploymentType,omitempty"`
	GeoCity                    *string  `json:"geoCity,omitempty"`
	GeoContinent               *string  `json:"geoContinent,omitempty"`
	GeoCountry                 *string  `json:"geoCountry,omitempty"`
	GeoLatitude                float64  `json:"geoLatitude"`
	GeoLocationID              string   `json:"geoLocationId"`
	GeoLongitude               float64  `json:"geoLongitude"`
	ID                         string   `json:"id"`
	Ips                        []string `json:"ips,omitempty"`
	LastModificationTimeMillis *int64   `json:"lastModificationTimeMillis,omitempty"`
	Name                       string   `json:"name"`
	Nodes                      []string `json:"nodes,omitempty"`
	Stage                      *string  `json:"stage,omitempty"`
	Status                     *string  `json:"status,omitempty"`
	Type                       string   `json:"type,omitempty"`
}

func (me *locationCollectionElement) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"capabilities":                  me.Capabilities,
		"cloud_platform":                me.CloudPlatform,
		"deployment_type":               me.DeploymentType,
		"geo_city":                      me.GeoCity,
		"geo_continent":                 me.GeoContinent,
		"geo_country":                   me.GeoCountry,
		"geo_latitude":                  me.GeoLatitude,
		"geo_location_id":               me.GeoLocationID,
		"geo_longitude":                 me.GeoLongitude,
		"id":                            me.ID,
		"ips":                           me.Ips,
		"last_modification_time_millis": me.LastModificationTimeMillis,
		"name":                          me.Name,
		"nodes":                         me.Nodes,
		"stage":                         me.Stage,
		"status":                        me.Status,
		"type":                          me.Type,
	})
}

// listLocations lists the locations matching the given options and returns their summaries.
func listLocations(ctx context.Context, client locationsClient, opts synthetic.ListLocationsOptions) ([]locationCollectionElement, error) {
	response, err := client.ListLocations(ctx, opts)
	if err != nil {
		return nil, err
	}

	summaries := make([]locationCollectionElement, 0, len(response.Objects))
	for _, object := range response.Objects {
		var summary locationCollectionElement
		if err := json.Unmarshal(object, &summary); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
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

func (me *locationDetail) MarshalHCL(properties hcl.Properties) error {
	if err := me.PrivateSyntheticLocation.MarshalHCL(properties); err != nil {
		return err
	}
	return properties.EncodeAll(map[string]any{
		"id":              me.PrivateSyntheticLocation.ID,
		"type":            string(me.PrivateSyntheticLocation.Type),
		"browser_type":    me.BrowserType,
		"browser_version": me.BrowserVersion,
		"capabilities":    me.Capabilities,
		"cloud_platform":  me.CloudPlatform,
		"ips":             me.IPs,
		"stage":           me.Stage,
	})
}

// getLocation fetches the location with the given ID and returns its HCL properties.
func getLocation(ctx context.Context, client locationsClient, id string) (*locationDetail, error) {
	response, err := client.GetLocation(ctx, id)
	if err != nil {
		return nil, err
	}

	var detail locationDetail
	if err := json.Unmarshal(response.Data, &detail); err != nil {
		return nil, err
	}

	return &detail, nil
}
