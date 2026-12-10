package api

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestProviderConfiguration 验证生成的客户端是否与明确选择的提供方相匹配
func TestProviderConfiguration(t *testing.T) {
	origin := os.Getenv("CERUNITE_TEST_API_ORIGIN")
	if origin == "" {
		t.Skip("set CERUNITE_TEST_API_ORIGIN for read-only provider conformance")
	}
	client, err := New(Config{Origin: origin, FrontendOrigin: os.Getenv("CERUNITE_TEST_FRONTEND_ORIGIN"), AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	configuration, err := client.GetPublicConfig(ctx, GetPublicConfigInput{})
	if err != nil {
		t.Fatal(err)
	}
	if configuration.BrandName == "" || configuration.AccountURL == "" || configuration.DefaultLocale == "" {
		t.Fatal("incomplete public configuration")
	}
}
