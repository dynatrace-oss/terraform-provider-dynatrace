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

// MockSyntheticNodesClient implements NodesClient of the synthetic v2 nodes data source for testing.
type MockSyntheticNodesClient struct {
	ListNodesFn func(ctx context.Context, opts synthetic.ListNodesOptions) (coreapi.ListResponse, error)
	GetNodeFn   func(ctx context.Context, id string) (coreapi.Response, error)
}

func (m *MockSyntheticNodesClient) ListNodes(ctx context.Context, opts synthetic.ListNodesOptions) (coreapi.ListResponse, error) {
	return m.ListNodesFn(ctx, opts)
}

func (m *MockSyntheticNodesClient) GetNode(ctx context.Context, id string) (coreapi.Response, error) {
	return m.GetNodeFn(ctx, id)
}
