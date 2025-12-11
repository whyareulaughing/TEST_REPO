package dao

import (
	"database/sql"
	"encoding/json"

	"github.com/XiaoMi/xiaomi-miloco/go-miloco/pkg/database"
)

type KVDao struct {
	DB *sql.DB
}

func NewKVDao() *KVDao {
	return &KVDao{DB: database.DB}
}

func (dao *KVDao) Set(key, value string) error {
	query := `
		INSERT INTO kv (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = excluded.updated_at
	`
	_, err := dao.DB.Exec(query, key, value)
	return err
}

func (dao *KVDao) Get(key string) (string, error) {
	var value string
	err := dao.DB.QueryRow("SELECT value FROM kv WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// DeviceInfoKeys constants
const (
	CameraInfoKey = "CAMERA_INFO_KEY"
	DeviceInfoKey = "DEVICE_INFO_KEY"
	SceneInfoKey  = "SCENE_INFO_KEY"
	UserInfoKey   = "USER_INFO_KEY"
)

// AuthConfigKeys constants
const (
	MiotTokenInfoKey = "MIOT_TOKEN_INFO_KEY"
)

// Helper methods for structured data

func (dao *KVDao) GetStruct(key string, target interface{}) error {
	val, err := dao.Get(key)
	if err != nil {
		return err
	}
	if val == "" {
		return nil // Or error if strict
	}
	return json.Unmarshal([]byte(val), target)
}

func (dao *KVDao) SetStruct(key string, data interface{}) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return dao.Set(key, string(bytes))
}
