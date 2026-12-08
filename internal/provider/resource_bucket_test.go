package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestBucketSchemaPreservesRemoteEncryptionMode(t *testing.T) {
	t.Parallel()

	var response resource.SchemaResponse
	(&bucketResource{}).Schema(context.Background(), resource.SchemaRequest{}, &response)

	encryption, ok := response.Schema.Attributes["encryption_mode"].(schema.StringAttribute)
	if !ok || !encryption.Optional || !encryption.Computed {
		t.Fatalf("encryption_mode = %#v", response.Schema.Attributes["encryption_mode"])
	}
	if encryption.Default != nil {
		t.Fatal("encryption_mode must preserve remote state when omitted")
	}
	if _, exists := response.Schema.Attributes["kms_key_id"]; exists {
		t.Fatal("kms_key_id must not be part of the bucket schema")
	}
}

func TestBucketSettingsRequestDefaultsOnlyUnsetCreateValues(t *testing.T) {
	t.Parallel()

	request := (&bucketModel{}).settingsRequest()
	if request.EncryptionMode != "none" {
		t.Fatalf("encryption mode = %q, want none", request.EncryptionMode)
	}
	if request.WebsiteIndex != "index.html" {
		t.Fatalf("website index = %q, want index.html", request.WebsiteIndex)
	}
}

func TestBucketSettingsRequestCarriesManagedEncryption(t *testing.T) {
	t.Parallel()

	quota := int64(20 << 30)
	model := bucketModel{
		Versioning:     types.BoolValue(true),
		QuotaBytes:     types.Int64Value(quota),
		RetentionDays:  types.Int64Value(30),
		TierAfterDays:  types.Int64Value(7),
		WebsiteEnabled: types.BoolValue(false),
		WebsiteIndex:   types.StringValue("index.html"),
		WebsiteError:   types.StringValue("error.html"),
		EncryptionMode: types.StringValue("sse-s2"),
	}

	request := model.settingsRequest()
	if request.EncryptionMode != "sse-s2" {
		t.Fatalf("encryption mode = %q", request.EncryptionMode)
	}
	if request.QuotaBytes == nil || *request.QuotaBytes != quota {
		t.Fatalf("quota = %#v", request.QuotaBytes)
	}
	if request.DefaultRetentionDays != 30 || request.TierAfterDays != 7 {
		t.Fatalf("retention = %d, tier = %d", request.DefaultRetentionDays, request.TierAfterDays)
	}
}
