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

package location

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api"
	location "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/location/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"

	api2 "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

type service struct {
	client *synthetic.Client
}

const desiredEventualConsistencySuccesses = 5

var eventualConsistencyTimeout = 10 * time.Second

func Service(clientSet rest.ClientSet) (settings.CRUDService[*location.PrivateSyntheticLocation], error) {
	client, err := clientSet.PlatformClient()
	if err != nil {
		return nil, err
	}
	return &service{synthetic.NewClient(client)}, nil
}

func (me *service) Get(ctx context.Context, id string, v *location.PrivateSyntheticLocation) error {
	response, err := me.client.GetLocation(ctx, id)

	if err != nil {
		return err
	}

	return json.Unmarshal(response.Data, &v)
}

func (me *service) SchemaID() string {
	return "platform:synthetic:location"
}

func (me *service) List(ctx context.Context) (api.Stubs, error) {
	listResponse, err := me.client.ListLocations(ctx, synthetic.ListLocationsOptions{
		Type: "PRIVATE",
	})
	if err != nil {
		return nil, err
	}

	var stubs api.Stubs
	for _, r := range listResponse.Objects {
		var stub api.Stub
		if err := json.Unmarshal(r, &stub); err != nil {
			return nil, err
		}
		stubs = append(stubs, &api.Stub{ID: stub.ID, Name: stub.Name})
	}

	return stubs, nil
}

func (me *service) Create(ctx context.Context, v *location.PrivateSyntheticLocation) (*api.Stub, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	response, err := me.client.CreateLocation(ctx, data)
	if err != nil {
		return nil, err
	}

	var stub api.Stub
	if err := json.Unmarshal(response.Data, &stub); err != nil {
		return nil, err
	}
	stub.Name = v.Name

	// One successful GET after create doesn't mean it will always return the data.
	// It's not synced across all nodes, yet.
	// We need this retry inside create, else resources (e.g., monitors) that use the ID of the location may return an error that the location doesn't exist.
	for range desiredEventualConsistencySuccesses {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			time.Sleep(1 * time.Second) // adding some delay between creation and retries
			if err = me.waitUntilExists(ctx, stub.ID); err != nil {
				return nil, err
			}
		}
	}

	return &stub, nil
}

// waitUntilExists waits for the creation of the location. Even though the API returns 201 (not 202), the location may not be available yet.
func (me *service) waitUntilExists(ctx context.Context, id string) error {
	return retry.RetryContext(ctx, eventualConsistencyTimeout, func() *retry.RetryError {
		_, err := me.client.GetLocation(ctx, id)

		if err == nil {
			return nil
		}

		if restError, ok := errors.AsType[api2.APIError](err); ok && restError.StatusCode == http.StatusNotFound {
			return retry.RetryableError(err)
		}

		return retry.NonRetryableError(err)
	})
}

func (me *service) Update(ctx context.Context, id string, v *location.PrivateSyntheticLocation) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}

	_, err = me.client.UpdateLocation(ctx, id, data)
	return err
}

func (me *service) Delete(ctx context.Context, id string) error {
	return me.client.DeleteLocation(ctx, id)
}
