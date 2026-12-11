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

package testing

import (
	"context"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

// MockSyntheticLocationsClient implements LocationsClient of the synthetic v2 location data sources for testing.
type MockSyntheticLocationsClient struct {
	ListLocationsFn func(ctx context.Context, opts synthetic.ListLocationsOptions) (coreapi.ListResponse, error)
	GetLocationFn   func(ctx context.Context, id string) (coreapi.Response, error)
}

func (m *MockSyntheticLocationsClient) ListLocations(ctx context.Context, opts synthetic.ListLocationsOptions) (coreapi.ListResponse, error) {
	return m.ListLocationsFn(ctx, opts)
}

func (m *MockSyntheticLocationsClient) GetLocation(ctx context.Context, id string) (coreapi.Response, error) {
	return m.GetLocationFn(ctx, id)
}
