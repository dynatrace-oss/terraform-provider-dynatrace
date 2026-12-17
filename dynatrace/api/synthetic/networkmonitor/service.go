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

package networkmonitor

import (
	"context"
	"encoding/json"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/settings"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

const SchemaID = "platform:synthetic:monitors:network"

type monitorsClient interface {
	ListMonitors(ctx context.Context, opts synthetic.ListMonitorsOptions) (coreapi.ListResponse, error)
	GetMonitor(ctx context.Context, id string) (coreapi.Response, error)
	CreateMonitor(ctx context.Context, body []byte) (coreapi.Response, error)
	UpdateMonitor(ctx context.Context, id string, body []byte) (coreapi.Response, error)
	DeleteMonitor(ctx context.Context, id string) error
}

type service struct {
	client monitorsClient
}

func Service(clientSet rest.ClientSet) (settings.CRUDService[*monitor.Settings], error) {
	client, err := clientSet.PlatformClient()
	if err != nil {
		return nil, err
	}
	return ServiceWithClient(synthetic.NewClient(client)), nil
}

func ServiceWithClient(client monitorsClient) settings.CRUDService[*monitor.Settings] {
	return &service{client}
}

// SkipReadAfterWrite skips the GET after create/update, as the API is eventually consistent and would return incomplete data (e.g. missing tags).
// The values from the configuration are trusted instead, so that `terraform apply` isn't slowed down by waiting for the API.
func (me *service) SkipReadAfterWrite() bool {
	return true
}

func (me *service) SchemaID() string {
	return SchemaID
}

func (me *service) List(ctx context.Context) (api.Stubs, error) {
	listResponse, err := me.client.ListMonitors(ctx, synthetic.ListMonitorsOptions{
		MonitorSelector: "type(" + string(monitor.MonitorTypes.NetworkAvailability) + ")",
	})
	if err != nil {
		return nil, err
	}

	stubs := api.Stubs{}
	for _, object := range listResponse.Objects {
		var stub api.Stub
		if err := json.Unmarshal(object, &stub); err != nil {
			return nil, err
		}
		stubs = append(stubs, &api.Stub{ID: stub.ID, Name: stub.Name})
	}
	return stubs, nil
}

func (me *service) Get(ctx context.Context, id string, v *monitor.Settings) error {
	response, err := me.client.GetMonitor(ctx, id)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(response.Data, v); err != nil {
		return err
	}
	// Tags set by rules can't be modified, only the ones from the user are managed.
	v.Tags = common.FilterUserTags(v.Tags)
	return nil
}

func (me *service) Create(ctx context.Context, v *monitor.Settings) (*api.Stub, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	response, err := me.client.CreateMonitor(ctx, data)
	if err != nil {
		return nil, err
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(response.Data, &created); err != nil {
		return nil, err
	}

	return &api.Stub{ID: created.ID, Name: v.Name}, nil
}

func (me *service) Update(ctx context.Context, id string, v *monitor.Settings) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = me.client.UpdateMonitor(ctx, id, data)
	return err
}

func (me *service) Delete(ctx context.Context, id string) error {
	return me.client.DeleteMonitor(ctx, id)
}
