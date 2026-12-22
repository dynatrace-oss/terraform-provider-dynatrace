//go:build integration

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

package locations_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing/api"
)

func TestAccDataSource(t *testing.T) {
	t.Skip()
	const location = "dynatrace_synthetic_v2_location.example"
	var checks []resource.TestCheckFunc
	for _, ds := range []string{"data.dynatrace_synthetic_v2_location.by_id", "data.dynatrace_synthetic_v2_location.by_name"} {
		checks = append(checks, resource.TestCheckResourceAttr(ds, "type", "PRIVATE"))
		for _, attr := range []string{
			"id",
			"name",
			"city",
			"country_code",
			"region_code",
			"latitude",
			"longitude",
			"deployment_type",
			"min_active_gate_count",
			"max_active_gate_count",
		} {
			checks = append(checks, resource.TestCheckResourceAttrPair(ds, attr, location, attr))
		}
	}

	api.TestAccSingle(t, "testdata/terraform/singular.tf", api.TestAccOptions{ExternalProviders: api.TimeProvider, Check: resource.ComposeAggregateTestCheckFunc(checks...)})
}

func TestAccDataSourceMultiple(t *testing.T) {
	t.Skip()
	const location = "dynatrace_synthetic_v2_location.example"
	const private = "data.dynatrace_synthetic_v2_locations.private_by_name"
	const public = "data.dynatrace_synthetic_v2_locations.public"

	api.TestAccSingle(t, "testdata/terraform/multiple.tf", api.TestAccOptions{ExternalProviders: api.TimeProvider, Check: resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(private, "locations.#", "1"),
		resource.TestCheckResourceAttrPair(private, "locations.0.id", location, "id"),
		resource.TestCheckResourceAttrPair(private, "locations.0.name", location, "name"),
		resource.TestCheckResourceAttr(private, "locations.0.type", "PRIVATE"),
		resource.TestCheckResourceAttr(private, "locations.0.deployment_type", "STANDARD"),
		resource.TestCheckResourceAttrPair(private, "locations.0.geo_latitude", location, "latitude"),
		resource.TestCheckResourceAttrPair(private, "locations.0.geo_longitude", location, "longitude"),
		resource.TestCheckResourceAttrSet(public, "locations.0.id"),
		resource.TestCheckResourceAttr(public, "locations.0.type", "PUBLIC"),
	)})
}
