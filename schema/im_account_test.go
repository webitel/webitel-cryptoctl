package schema_test

import (
	"reflect"
	"testing"

	cryptoschema "github.com/webitel/crypto/cryptostore/schema"

	"github.com/webitel/webitel-cryptoctl/schema"
)

// TestIMAccountPath: im-account-service stores a leaf the schema does not cover in plaintext.
func TestIMAccountPath(t *testing.T) {
	unit := schema.IMAccount.Units["im_account.app"]
	if unit == nil || unit.Fields["config"] == nil {
		t.Fatal("im_account.app.config is not described")
	}

	want := []cryptoschema.FieldNested{{Path: []string{"service", "push_service", "web_push", "private_key"}}}
	if got := unit.Fields["config"].Nested; !reflect.DeepEqual(got, want) {
		t.Errorf("config nested = %v, want %v", got, want)
	}
}
