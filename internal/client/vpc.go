package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

// GetVPC retrieves a VPC by ID
func (c *Client) GetVPC(ctx context.Context, id string) (*models.VPC, error) {
	var vpc models.VPC
	path := fmt.Sprintf("/api/network-manager/v1/domain/%s/project/%s/network/%s", c.Organization, c.ProjectName, id)
	err := c.Get(ctx, path, &vpc)
	if err != nil {
		return nil, err
	}
	return &vpc, nil
}

// ListVPCs retrieves all VPCs
func (c *Client) ListVPCs(ctx context.Context) (*models.VPCListResponse, error) {
	var response models.VPCListResponse
	path := fmt.Sprintf("/api/network-manager/v1/domain/%s/project/%s/networks", c.Organization, c.ProjectName)
	err := c.Get(ctx, path, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// CreateVPC creates a new VPC and waits up to 30 minutes for the operation to finish.
func (c *Client) CreateVPC(ctx context.Context, req *models.CreateVPCRequest) (*models.VPC, error) {
	return c.CreateVPCWithTimeout(ctx, req, 30*time.Minute)
}

// CreateVPCWithTimeout creates a new VPC and waits up to timeout for the operation to finish.
func (c *Client) CreateVPCWithTimeout(ctx context.Context, req *models.CreateVPCRequest, timeout time.Duration) (*models.VPC, error) {
	if req != nil && strings.TrimSpace(req.Region) == "" {
		req.Region = c.Region
	}

	var raw json.RawMessage
	path := fmt.Sprintf("/api/network-manager/v1/domain/%s/project/%s/network", c.Organization, c.ProjectName)
	err := c.Post(ctx, path, req, &raw)
	if err != nil {
		return nil, err
	}

	vpc, operationID := createdVPCFromResponse(raw)
	if operationID != "" {
		err = c.WaitForOperation(ctx, operationID, timeout)
		if err != nil {
			return nil, fmt.Errorf("failed to create VPC: %w", err)
		}
		if vpc != nil && vpc.ID != "" {
			return c.waitForVPCReady(ctx, vpc.ID, timeout)
		}
	}

	if vpc == nil || vpc.ID == "" {
		found, findErr := c.findVPCByName(ctx, req.Name)
		if findErr != nil {
			return nil, fmt.Errorf("VPC create response had no network id: %w", findErr)
		}
		vpc = found
	}
	if vpc == nil || vpc.ID == "" {
		return nil, fmt.Errorf("VPC %q was created but the response had no network id", req.Name)
	}

	return c.waitForVPCReady(ctx, vpc.ID, timeout)
}

// createdVPCFromResponse accepts either the network object the API returns
// or the older {vpc, operation_id} wrapper.
func createdVPCFromResponse(raw json.RawMessage) (*models.VPC, string) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, ""
	}

	var wrapped struct {
		VPC         *models.VPC `json:"vpc"`
		Network     *models.VPC `json:"network"`
		OperationID string      `json:"operation_id,omitempty"`
	}
	if err := json.Unmarshal(trimmed, &wrapped); err == nil {
		if wrapped.VPC != nil && wrapped.VPC.ID != "" {
			return wrapped.VPC, wrapped.OperationID
		}
		if wrapped.Network != nil && wrapped.Network.ID != "" {
			return wrapped.Network, wrapped.OperationID
		}
		if wrapped.OperationID != "" {
			return nil, wrapped.OperationID
		}
	}

	var direct models.VPC
	if err := json.Unmarshal(trimmed, &direct); err == nil && direct.ID != "" {
		return &direct, ""
	}
	return nil, ""
}

func (c *Client) findVPCByName(ctx context.Context, name string) (*models.VPC, error) {
	list, err := c.ListVPCs(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list.Items {
		if list.Items[i].Name == name {
			return &list.Items[i], nil
		}
	}
	return nil, nil
}

func (c *Client) waitForVPCReady(ctx context.Context, id string, timeout time.Duration) (*models.VPC, error) {
	deadline := time.Now().Add(timeout)
	poll := 5 * time.Second
	var lastState string

	for {
		vpc, err := c.GetVPC(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("failed to read VPC %s: %w", id, err)
		}
		lastState = vpc.State
		switch strings.ToLower(strings.TrimSpace(vpc.State)) {
		case "allocated", "active", "available", "created":
			return vpc, nil
		case "failed", "error":
			msg := strings.TrimSpace(vpc.ErrorMessage)
			if msg == "" {
				msg = "the platform marked the network Failed"
			}
			return nil, fmt.Errorf("VPC creation failed: %s", msg)
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("VPC creation timed out after %v waiting for Allocated, current state: %s", timeout, lastState)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(poll):
		}
	}
}

// UpdateVPC updates an existing VPC
func (c *Client) UpdateVPC(ctx context.Context, id string, req *models.UpdateVPCRequest) (*models.VPC, error) {
	var response struct {
		VPC         *models.VPC `json:"vpc"`
		OperationID string      `json:"operation_id,omitempty"`
	}

	path := fmt.Sprintf("/api/network-manager/v1/domain/%s/project/%s/network/%s", c.Organization, c.ProjectName, id)
	err := c.Put(ctx, path, req, &response)
	if err != nil {
		return nil, err
	}

	// If there's an operation ID, wait for completion
	if response.OperationID != "" {
		err = c.WaitForOperation(ctx, response.OperationID, 5*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("failed to update VPC: %w", err)
		}

		// Retrieve the updated VPC
		return c.GetVPC(ctx, id)
	}

	return response.VPC, nil
}

// DeleteVPC deletes a VPC
func (c *Client) DeleteVPC(ctx context.Context, id string) error {
	path := fmt.Sprintf("/api/network-manager/v1/domain/%s/project/%s/network/%s", c.Organization, c.ProjectName, id)
	err := c.Delete(ctx, path)
	if err != nil {
		return err
	}

	// Wait for VPC to be deleted (poll until 404)
	for i := 0; i < 60; i++ {
		_, err := c.GetVPC(ctx, id)
		if err != nil {
			if IsNotFoundError(err) {
				return nil
			}
			return err
		}
		time.Sleep(5 * time.Second)
	}

	return fmt.Errorf("VPC deletion timed out")
}
