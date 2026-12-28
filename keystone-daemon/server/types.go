package server

// Request and response types.
type (
	GetVersionRequest       struct{}
	GetVersionResponse      struct{}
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
)

// Function signatures for user provided logic.
type (
	GetVersionFunc      func(GetVersionRequest) (GetVersionResponse, error)
	GetInventoryFunc    func(GetInventoryRequest) (GetInventoryResponse, error)
	CreateProvisionFunc func(CreateProvisionRequest) (CreateProvisionResponse, error)
	ListProvisionsFunc  func(ListProvisionsRequest) (ListProvisionsResponse, error)
	GetProvisionFunc    func(string, GetProvisionRequest) (GetProvisionResponse, error)
	UpdateProvisionFunc func(string, UpdateProvisionRequest) (UpdateProvisionResponse, error)
	DeleteProvisionFunc func(string, DeleteProvisionRequest) (DeleteProvisionResponse, error)
)

// Handlers holds the user-provided logic. All fields are required.
type Handlers struct {
	GetVersion      GetVersionFunc
	GetInventory    GetInventoryFunc
	CreateProvision CreateProvisionFunc
	ListProvisions  ListProvisionsFunc
	GetProvision    GetProvisionFunc
	UpdateProvision UpdateProvisionFunc
	DeleteProvision DeleteProvisionFunc
}
