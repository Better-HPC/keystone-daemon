package config

import "encoding/json"

type InputType string

const (
	InputTypeString  InputType = "STRING"
	InputTypeInteger InputType = "INTEGER"
	InputTypeFloat   InputType = "FLOAT"
)

type ProvisionState string

const (
	ProvisionStatePending ProvisionState = "PENDING"
	ProvisionStateReady   ProvisionState = "READY"
	ProvisionStateFailed  ProvisionState = "FAILED"
)

type Input struct {
	Name     string    `json:"name"`
	Type     InputType `json:"type"`
	Required bool      `json:"required"`
	Default  any       `json:"default"`
	Min      *float64  `json:"min"`
	Max      *float64  `json:"max"`
	Choices  []any     `json:"choices"`
}

type Resource struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Inputs []Input `json:"inputs"`
}

type Param struct {
	Name  string `json:"name" validate:"required"`
	Value any    `json:"value" validate:"required"`
}

type ProvisionReq struct {
	Request    int      `json:"request" validate:"required,gt=0"`
	Allocation int      `json:"allocation" validate:"required,gt=0"`
	Team       string   `json:"team" validate:"required"`
	Members    []string `json:"members" validate:"required,dive,required"`
	Project    *string  `json:"project" validate:"omitnil,min=1"`
	Resource   string   `json:"resource" validate:"required"`
	Params     []Param  `json:"params" validate:"required,dive"`
}

type Consumer struct {
	Request     int             `json:"request"`
	Allocation  int             `json:"allocation"`
	Team        string          `json:"team"`
	Project     *string         `json:"project"`
	Provisioned *float64        `json:"provisioned"`
	Consumed    *float64        `json:"consumed"`
	State       ProvisionState  `json:"state"`
	Context     json.RawMessage `json:"context"`
}

type ProvisionResp struct {
	Resource    string     `json:"resource"`
	Consumers   []Consumer `json:"consumers"`
	Capacity    *float64   `json:"capacity"`
	Provisioned *float64   `json:"provisioned"`
	Consumed    *float64   `json:"consumed"`
	Unit        *string    `json:"unit"`
}

type (
	GetInventoryRequest  struct{}
	GetInventoryResponse struct {
		Inventory []Resource `json:"inventory"`
	}

	CreateProvisionRequest struct {
		Resources []ProvisionReq `json:"resources" validate:"required,min=1,dive"`
	}
	CreateProvisionResponse struct {
		Resources []ProvisionResp `json:"resources"`
	}

	ListProvisionsRequest  struct{}
	ListProvisionsResponse struct {
		Resources []ProvisionResp `json:"resources"`
	}

	GetProvisionRequest  struct{}
	GetProvisionResponse struct{ ProvisionResp }

	UpdateProvisionRequest  struct{ ProvisionReq }
	UpdateProvisionResponse struct{ ProvisionResp }

	DeleteProvisionRequest struct {
		Request    int `json:"request" validate:"required,gt=0"`
		Allocation int `json:"allocation" validate:"required,gt=0"`
	}
	DeleteProvisionResponse struct{ ProvisionResp }

	GetVersionResponse struct {
		Version string `json:"version"`
	}
)

type (
	GetInventoryFunc    func(GetInventoryRequest) (GetInventoryResponse, error)
	CreateProvisionFunc func(CreateProvisionRequest) (CreateProvisionResponse, error)
	ListProvisionsFunc  func(ListProvisionsRequest) (ListProvisionsResponse, error)
	GetProvisionFunc    func(string, GetProvisionRequest) (GetProvisionResponse, error)
	UpdateProvisionFunc func(string, UpdateProvisionRequest) (UpdateProvisionResponse, error)
	DeleteProvisionFunc func(string, DeleteProvisionRequest) (DeleteProvisionResponse, error)
)

type Handlers struct {
	GetInventory    GetInventoryFunc
	CreateProvision CreateProvisionFunc
	ListProvisions  ListProvisionsFunc
	GetProvision    GetProvisionFunc
	UpdateProvision UpdateProvisionFunc
	DeleteProvision DeleteProvisionFunc
}
