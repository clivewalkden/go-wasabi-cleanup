package wasabi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func unsetAWSEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"AWS_CONFIG_FILE",
		"AWS_SHARED_CREDENTIALS_FILE",
		"AWS_ACCESS_KEY_ID",
		"AWS_SECRET_ACCESS_KEY",
	} {
		prev, existed := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		k, old, had := key, prev, existed
		t.Cleanup(func() {
			if had {
				_ = os.Setenv(k, old)
			} else {
				_ = os.Unsetenv(k)
			}
		})
	}
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte("[default]\n"), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestValidateAWSProfileFiles(t *testing.T) {
	tests := []struct {
		name         string
		profile      string
		createConfig bool
		createCreds  bool
		configIsDir  bool
		env          map[string]string
		customFiles  bool
		wantErr      bool
		wantSubstrs  []string
	}{
		{
			name:         "both files present",
			profile:      "wasabi",
			createConfig: true,
			createCreds:  true,
			wantErr:      false,
		},
		{
			name:        "both files missing",
			profile:     "wasabi",
			wantErr:     true,
			wantSubstrs: []string{"missing AWS config file", "missing AWS credentials file"},
		},
		{
			name:        "only config missing",
			profile:     "wasabi",
			createCreds: true,
			wantErr:     true,
			wantSubstrs: []string{"missing AWS config file"},
		},
		{
			name:         "only credentials missing",
			profile:      "wasabi",
			createConfig: true,
			wantErr:      true,
			wantSubstrs:  []string{"missing AWS credentials file"},
		},
		{
			name:        "config path is directory",
			profile:     "wasabi",
			configIsDir: true,
			createCreds: true,
			wantErr:     true,
			wantSubstrs: []string{"is a directory"},
		},
		{
			name:    "env credentials bypass files when no profile set",
			profile: "",
			env: map[string]string{
				"AWS_ACCESS_KEY_ID":     "test-key",
				"AWS_SECRET_ACCESS_KEY": "test-secret",
			},
			wantErr: false,
		},
		{
			name:    "explicit profile still requires files even with env credentials",
			profile: "wasabi",
			env: map[string]string{
				"AWS_ACCESS_KEY_ID":     "test-key",
				"AWS_SECRET_ACCESS_KEY": "test-secret",
			},
			wantErr:     true,
			wantSubstrs: []string{"missing AWS config file", "missing AWS credentials file"},
		},
		{
			name:         "respects AWS_CONFIG_FILE and AWS_SHARED_CREDENTIALS_FILE overrides",
			profile:      "wasabi",
			customFiles:  true,
			createConfig: true,
			createCreds:  true,
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetAWSEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			home := t.TempDir()
			cfgPath := filepath.Join(home, ".aws", "config")
			credsPath := filepath.Join(home, ".aws", "credentials")

			if tt.customFiles {
				cfgPath = filepath.Join(home, "custom", "cfg")
				credsPath = filepath.Join(home, "custom", "creds")
				t.Setenv("AWS_CONFIG_FILE", cfgPath)
				t.Setenv("AWS_SHARED_CREDENTIALS_FILE", credsPath)
			}

			if tt.configIsDir {
				if err := os.MkdirAll(cfgPath, 0755); err != nil {
					t.Fatalf("mkdir config dir: %v", err)
				}
			} else if tt.createConfig {
				writeFile(t, cfgPath)
			}

			if tt.createCreds {
				writeFile(t, credsPath)
			}

			err := ValidateAWSProfileFiles(home, tt.profile)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateAWSProfileFiles() error = %v, wantErr %v", err, tt.wantErr)
			}
			for _, sub := range tt.wantSubstrs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q missing %q", err.Error(), sub)
				}
			}
		})
	}
}
