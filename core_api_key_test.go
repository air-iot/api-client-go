package api_client_go

import (
	"context"
	"testing"
)

func TestCreateAPIKeyRejectsNilData(t *testing.T) {
	client := &Client{}
	if err := client.CreateAPIKey(context.Background(), "project", nil, nil); err == nil {
		t.Fatal("CreateAPIKey should reject nil createData")
	}
}

func TestDeleteAPIKeyRejectsEmptyID(t *testing.T) {
	client := &Client{}
	if err := client.DeleteAPIKey(context.Background(), "project", "", nil); err == nil {
		t.Fatal("DeleteAPIKey should reject an empty id")
	}
}
