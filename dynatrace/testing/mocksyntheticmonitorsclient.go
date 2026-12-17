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

// MockSyntheticMonitorsClient implements the monitors client of the synthetic v2 monitor resources for testing.
type MockSyntheticMonitorsClient struct {
	ListMonitorsFn  func(ctx context.Context, opts synthetic.ListMonitorsOptions) (coreapi.ListResponse, error)
	GetMonitorFn    func(ctx context.Context, id string) (coreapi.Response, error)
	CreateMonitorFn func(ctx context.Context, body []byte) (coreapi.Response, error)
	UpdateMonitorFn func(ctx context.Context, id string, body []byte) (coreapi.Response, error)
	DeleteMonitorFn func(ctx context.Context, id string) error
}

func (m *MockSyntheticMonitorsClient) ListMonitors(ctx context.Context, opts synthetic.ListMonitorsOptions) (coreapi.ListResponse, error) {
	return m.ListMonitorsFn(ctx, opts)
}

func (m *MockSyntheticMonitorsClient) GetMonitor(ctx context.Context, id string) (coreapi.Response, error) {
	return m.GetMonitorFn(ctx, id)
}

func (m *MockSyntheticMonitorsClient) CreateMonitor(ctx context.Context, body []byte) (coreapi.Response, error) {
	return m.CreateMonitorFn(ctx, body)
}

func (m *MockSyntheticMonitorsClient) UpdateMonitor(ctx context.Context, id string, body []byte) (coreapi.Response, error) {
	return m.UpdateMonitorFn(ctx, id, body)
}

func (m *MockSyntheticMonitorsClient) DeleteMonitor(ctx context.Context, id string) error {
	return m.DeleteMonitorFn(ctx, id)
}
