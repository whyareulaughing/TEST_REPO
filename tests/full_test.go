package tests

import (
	"os"
	"testing"

	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/miot"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/server/dao"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/pkg/database"
)

func TestDBAndKV(t *testing.T) {
	// Setup temporary DB
	tmpDB := "test_kv.db"
	defer os.Remove(tmpDB)

	err := database.Init(database.Config{Path: tmpDB})
	if err != nil {
		t.Fatalf("Failed to init database: %v", err)
	}

	kvDao := dao.NewKVDao()
	key := "test_key"
	value := "test_value"

	// Test Set
	err = kvDao.Set(key, value)
	if err != nil {
		t.Errorf("Failed to set KV: %v", err)
	}

	// Test Get
	got, err := kvDao.Get(key)
	if err != nil {
		t.Errorf("Failed to get KV: %v", err)
	}
	if got != value {
		t.Errorf("Expected %s, got %s", value, got)
	}
}

func TestTokenPersistence(t *testing.T) {
	// Setup temporary DB
	tmpDB := "test_token_kv.db"
	defer os.Remove(tmpDB)
	
	// Re-init db for this test (or reuse if careful)
	_ = database.Init(database.Config{Path: tmpDB})

	kvDao := dao.NewKVDao()
	
	tokenInfo := miot.OAuthInfo{
		AccessToken: "test_access_token",
		RefreshToken: "test_refresh_token",
		ExpiresIn: 3600,
		MacKey: "test_mac_key",
	}

	// Persist
	err := kvDao.SetStruct(dao.MiotTokenInfoKey, tokenInfo)
	if err != nil {
		t.Fatalf("Failed to persist token info: %v", err)
	}

	// Retrieve
	var retrieved miot.OAuthInfo
	err = kvDao.GetStruct(dao.MiotTokenInfoKey, &retrieved)
	if err != nil {
		t.Fatalf("Failed to retrieve token info: %v", err)
	}

	if retrieved.AccessToken != tokenInfo.AccessToken {
		t.Errorf("Expected token %s, got %s", tokenInfo.AccessToken, retrieved.AccessToken)
	}
}
