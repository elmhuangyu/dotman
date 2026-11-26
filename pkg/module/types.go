package module

// OperationType represents the type of operation performed
type OperationType string

const (
	OperationCreateLink     OperationType = "create_link"
	OperationCreateTemplate OperationType = "create_template"
	OperationForceLink      OperationType = "force_link"
	OperationForceTemplate  OperationType = "force_template"
	OperationSkip           OperationType = "skip"
)

// OperationResult unified result type for all operations
type OperationResult struct {
	Type     OperationType          `json:"type"`
	Source   string                 `json:"source"`
	Target   string                 `json:"target"`
	Success  bool                   `json:"success"`
	Error    error                  `json:"error,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// InstallConfig contains configuration for install operations
type InstallConfig struct {
	Mkdir       bool              `json:"mkdir"`
	Force       bool              `json:"force"`
	IgnoreState bool              `json:"ignore_state"`
	Vars        map[string]string `json:"vars,omitempty"`
	StatePath   string            `json:"state_path"`
}

// UninstallConfig contains configuration for uninstall operations
type UninstallConfig struct {
	BackupModified bool   `json:"backup_modified"`
	StatePath      string `json:"state_path"`
}
