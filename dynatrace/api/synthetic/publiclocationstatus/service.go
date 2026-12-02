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

package publiclocationstatus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api"
	status "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/publiclocationstatus/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/settings"

	api2 "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

// ID is the fixed ID of the singleton, as the API has no identifier for the public locations status.
const ID = "dynatrace_synthetic_v2_public_location_status"

// defaultEnabled is the value public locations are reset to when the resource is deleted.
const defaultEnabled = true

type service struct {
	client *synthetic.Client
}

func Service(clientSet rest.ClientSet) (settings.CRUDService[*status.PublicLocationStatus], error) {
	client, err := clientSet.PlatformClient()
	if err != nil {
		return nil, err
	}
	return &service{synthetic.NewClient(client)}, nil
}

func (me *service) SchemaID() string {
	return "platform:synthetic:public-locations-status"
}

func (me *service) List(ctx context.Context) (api.Stubs, error) {
	return api.Stubs{&api.Stub{ID: ID, Name: ID}}, nil
}

func (me *service) Get(ctx context.Context, id string, v *status.PublicLocationStatus) error {
	response, err := me.client.GetPublicLocationsStatus(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal(response.Data, v)
}

func (me *service) Create(ctx context.Context, v *status.PublicLocationStatus) (*api.Stub, error) {
	if err := me.Update(ctx, ID, v); err != nil {
		return nil, err
	}
	return &api.Stub{ID: ID, Name: ID}, nil
}

func (me *service) Update(ctx context.Context, id string, v *status.PublicLocationStatus) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err = me.client.UpdatePublicLocationsStatus(ctx, data); err != nil {
		return conflictError(err)
	}
	return nil
}

// conflictError turns the 409 returned when public locations are disabled while monitors are still assigned to them
// into a short message listing these monitors. Any other error, or a 409 without the monitor IDs, is returned unchanged.
func conflictError(err error) error {
	apiErr, ok := errors.AsType[api2.APIError](err)
	if !ok || apiErr.StatusCode != http.StatusConflict {
		return err
	}
	var body struct {
		ConflictingEntityIDs []string `json:"conflictingEntityIds"`
	}
	if json.Unmarshal(apiErr.Body, &body) != nil || len(body.ConflictingEntityIDs) == 0 {
		return err
	}
	return fmt.Errorf("public locations can't be disabled because monitors are still assigned to them: %s", strings.Join(body.ConflictingEntityIDs, ", "))
}

// Delete resets the status to its default (enabled), as the status itself can't be removed.
func (me *service) Delete(ctx context.Context, id string) error {
	return me.Update(ctx, id, &status.PublicLocationStatus{Enabled: defaultEnabled})
}
