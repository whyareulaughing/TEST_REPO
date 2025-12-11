package miot

// MiotClient interface defines the contract for MIoT interactions
type MiotClient interface {
	Init() error
	GetDevices() ([]DeviceInfo, error)
	GetCameras() ([]CameraInfo, error)
	GetScenes() ([]SceneInfo, error)
	// Add other methods as needed
}

// DeviceInfo represents a generic MIoT device
type DeviceInfo struct {
	DID   string `json:"did"`
	Name  string `json:"name"`
	Model string `json:"model"`
	Token string `json:"token"`
	IP    string `json:"localip"`
	IsOnline bool `json:"isOnline"`
}

// CameraInfo represents a MIoT camera
type CameraInfo struct {
	DeviceInfo
	// Add camera specific fields
}

// SceneInfo represents a MIoT scene
type SceneInfo struct {
	SceneID string `json:"scene_id"`
	Name    string `json:"name"`
}

// UserInfo represents MIoT user info
type UserInfo struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}
