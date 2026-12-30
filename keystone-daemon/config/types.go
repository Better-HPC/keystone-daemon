package config

// Request and response types.
type (
	GetInventoryRequest     struct{}
	GetInventoryResponse    struct{}
	CreateProvisionRequest  struct{}
	CreateProvisionResponse struct{}
	ListProvisionsRequest   struct{}
	ListProvisionsResponse  struct{}
	GetProvisionRequest     struct{}
	GetProvisionResponse    struct{}
	UpdateProvisionRequest  struct{}
	UpdateProvisionResponse struct{}
	DeleteProvisionRequest  struct{}
	DeleteProvisionResponse struct{}
	GetVersionResponse      struct {
		Version string `json:"version"`
	}
)

// Function signatures for user provided logic.
type (
	GetInventoryFunc    func(GetInventoryRequest) (GetInventoryResponse, error)
	CreateProvisionFunc func(CreateProvisionRequest) (CreateProvisionResponse, error)
	ListProvisionsFunc  func(ListProvisionsRequest) (ListProvisionsResponse, error)
	GetProvisionFunc    func(string, GetProvisionRequest) (GetProvisionResponse, error)
	UpdateProvisionFunc func(string, UpdateProvisionRequest) (UpdateProvisionResponse, error)
	DeleteProvisionFunc func(string, DeleteProvisionRequest) (DeleteProvisionResponse, error)
)

// Handlers holds the user-provided logic. All fields are required.
type Handlers struct {
	GetInventory    GetInventoryFunc
	CreateProvision CreateProvisionFunc
	ListProvisions  ListProvisionsFunc
	GetProvision    GetProvisionFunc
	UpdateProvision UpdateProvisionFunc
	DeleteProvision DeleteProvisionFunc
}
