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
	"time"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"

	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

const SchemaID = "platform:synthetic:monitors:network"

// desiredEventualConsistencySuccesses is the number of successful GETs after which a created monitor is considered available.
// The API is not synced across all nodes immediately, so a single successful GET doesn't guarantee that it always returns the monitor.
const desiredEventualConsistencySuccesses = 5

var (
	eventualConsistencyTimeout = 70 * time.Second
	eventualConsistencyDelay   = 1 * time.Second
)

type service struct {
	client *synthetic.Client
}

func Service(clientSet rest.ClientSet) (settings.CRUDService[*monitor.Settings], error) {
	client, err := clientSet.PlatformClient()
	if err != nil {
		return nil, err
	}
	return &service{synthetic.NewClient(client)}, nil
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

	if err := me.waitUntilAvailable(ctx, created.ID); err != nil {
		return nil, err
	}

	return &api.Stub{ID: created.ID, Name: v.Name}, nil
}

// waitUntilAvailable waits until GET returns the monitor several times in a row, as it takes a while until it is available everywhere.
func (me *service) waitUntilAvailable(ctx context.Context, id string) error {
	for range desiredEventualConsistencySuccesses {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(eventualConsistencyDelay):
		}

		err := retry.RetryContext(ctx, eventualConsistencyTimeout, func() *retry.RetryError {
			_, err := me.client.GetMonitor(ctx, id)
			switch {
			case err == nil:
				return nil
			case rest.IsNotFoundError(err):
				return retry.RetryableError(err)
			default:
				return retry.NonRetryableError(err)
			}
		})
		if err != nil {
			return err
		}
	}
	return nil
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
