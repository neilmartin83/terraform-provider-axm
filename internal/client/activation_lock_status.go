// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
)

// ActivationLockStatusResponse represents the response for an activation lock
// status request.
type ActivationLockStatusResponse struct {
	Data  ActivationLockStatus `json:"data"`
	Links DocumentLinks        `json:"links"`
}

// ActivationLockStatus represents the activation lock status for an organization
// device.
type ActivationLockStatus struct {
	Type       string                        `json:"type"`
	ID         string                        `json:"id"`
	Attributes ActivationLockStatusAttribute `json:"attributes"`
}

// ActivationLockStatusAttribute represents activation lock status attributes.
type ActivationLockStatusAttribute struct {
	IsLocked *bool  `json:"isLocked,omitzero"`
	LockType string `json:"lockType,omitempty"`
}

// GetOrgDeviceActivationLockStatus retrieves the activation lock status for an
// organization device.
func (c *Client) GetOrgDeviceActivationLockStatus(ctx context.Context, deviceID string) (*ActivationLockStatus, error) {
	url := fmt.Sprintf("%s/v1/orgDevices/%s/activationLockStatus", c.baseURL, deviceID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.doRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp)
	}

	var response ActivationLockStatusResponse
	if err := json.UnmarshalRead(resp.Body, &response); err != nil {
		return nil, fmt.Errorf("failed to decode response JSON: %w", err)
	}

	return &response.Data, nil
}
