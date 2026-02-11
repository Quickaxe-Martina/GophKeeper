package model

import (
	"errors"
	"time"
)

// Data types
const (
	DataTypeCredentials = "credentials"
	DataTypeText        = "text"
	DataTypeBinary      = "binary"
	DataTypeCard        = "card"
)

// CreateDataRequest represents request to create new data
type CreateDataRequest struct {
	DataType string                 `json:"data_type"`
	Name     string                 `json:"name"`
	Data     map[string]interface{} `json:"data"`
	Metadata string                 `json:"metadata"`
}

// Validate validates CreateDataRequest
func (r *CreateDataRequest) Validate() error {
	if r.DataType == "" {
		return errors.New("data_type is required")
	}
	if r.Name == "" {
		return errors.New("name is required")
	}
	if r.Data == nil {
		return errors.New("data is required")
	}
	return nil
}

// UpdateDataRequest represents request to update data
type UpdateDataRequest struct {
	Name     string                 `json:"name,omitempty"`
	Data     map[string]interface{} `json:"data,omitempty"`
	Metadata string                 `json:"metadata,omitempty"`
}

// DataResponse represents data item response
type DataResponse struct {
	ID        string                 `json:"id"`
	DataType  string                 `json:"data_type"`
	Name      string                 `json:"name"`
	Data      map[string]interface{} `json:"data"`
	Metadata  string                 `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// SyncRequest represents synchronization request
type SyncRequest struct {
	LastSyncTime time.Time `json:"last_sync_time"`
}

// SyncResponse represents synchronization response
type SyncResponse struct {
	Data []DataResponse `json:"data"`
}
