package keychain

import (
	"strings"
	"testing"
)

func TestValidateSecretSize(t *testing.T) {
	for _, tt := range []struct {
		name    string
		secret  string
		wantErr bool
	}{
		{name: "at limit", secret: strings.Repeat("x", credentialBlobMaxSize)},
		{name: "over limit", secret: strings.Repeat("x", credentialBlobMaxSize+1), wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSecretSize("prod", tt.secret)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateSecretSize() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), `profile "prod"`) {
				t.Fatalf("error %q does not name profile", err)
			}
		})
	}
}
