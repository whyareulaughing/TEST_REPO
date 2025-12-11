package proxy

import (
	"log"

	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/miot"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/server/dao"
)

type MiotProxy struct {
	client *miot.Client
	kvDao  *dao.KVDao
	
	// Caches
	cameras map[string]miot.CameraInfo
	devices map[string]miot.DeviceInfo
	scenes  map[string]miot.SceneInfo
}

func NewMiotProxy(uuid, redirectURI string, kvDao *dao.KVDao) *MiotProxy {
	proxy := &MiotProxy{
		client: miot.NewClient(uuid, redirectURI),
		kvDao:  kvDao,
		cameras: make(map[string]miot.CameraInfo),
		devices: make(map[string]miot.DeviceInfo),
		scenes:  make(map[string]miot.SceneInfo),
	}
	
	// Load from cache on init
	proxy.loadFromCache()
	return proxy
}

func (p *MiotProxy) loadFromCache() {
	p.kvDao.GetStruct(dao.CameraInfoKey, &p.cameras)
	p.kvDao.GetStruct(dao.DeviceInfoKey, &p.devices)
	p.kvDao.GetStruct(dao.SceneInfoKey, &p.scenes)
	
	// Load Token Info
	var tokenInfo miot.OAuthInfo
	if err := p.kvDao.GetStruct(dao.MiotTokenInfoKey, &tokenInfo); err == nil && tokenInfo.AccessToken != "" {
		p.client.SetToken(tokenInfo.AccessToken)
		if tokenInfo.MacKey != "" {
			p.client.SetSSecurity(tokenInfo.MacKey)
		}
		log.Printf("Loaded MIoT token info from storage")
	}
}

func (p *MiotProxy) Login(code string) error {
	info, err := p.client.LoginWithCode(code)
	if err != nil {
		return err
	}
	
	// Persist
	if err := p.kvDao.SetStruct(dao.MiotTokenInfoKey, info); err != nil {
		log.Printf("Failed to persist token info: %v", err)
	}
	return nil
}

func (p *MiotProxy) RefreshAll() error {
	// Devices
	devices, err := p.client.GetDevices()
	if err != nil {
		log.Printf("Failed to refresh devices: %v", err)
	} else {
		devMap := make(map[string]miot.DeviceInfo)
		for _, d := range devices {
			devMap[d.DID] = d
		}
		p.devices = devMap
		p.kvDao.SetStruct(dao.DeviceInfoKey, p.devices)
	}

	// Cameras
	cameras, err := p.client.GetCameras()
	if err != nil {
		log.Printf("Failed to refresh cameras: %v", err)
	} else {
		camMap := make(map[string]miot.CameraInfo)
		for _, c := range cameras {
			camMap[c.DID] = c
		}
		p.cameras = camMap
		p.kvDao.SetStruct(dao.CameraInfoKey, p.cameras)
	}

	// Scenes
	scenes, err := p.client.GetScenes()
	if err != nil {
		log.Printf("Failed to refresh scenes: %v", err)
	} else {
		sceneMap := make(map[string]miot.SceneInfo)
		for _, s := range scenes {
			sceneMap[s.SceneID] = s
		}
		p.scenes = sceneMap
		p.kvDao.SetStruct(dao.SceneInfoKey, p.scenes)
	}

	return nil
}

func (p *MiotProxy) GetDevices() map[string]miot.DeviceInfo {
	return p.devices
}

func (p *MiotProxy) GetCameras() map[string]miot.CameraInfo {
	return p.cameras
}
