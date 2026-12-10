package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func unsetPulsecheckEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		"PULSECHECK_HTTP_ADDR",
		"PULSECHECK_READ_TIMEOUT",
		"PULSECHECK_WRITE_TIMEOUT",
		"PULSECHECK_IDLE_TIMEOUT",
		"PULSECHECK_SHUTDOWN_TIMEOUT",
	}

	original := make(map[string]string)
	existed := make(map[string]bool)

	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		original[key] = value
		existed[key] = ok
	}

	t.Cleanup(func() {
		for _, key := range keys {
			if existed[key] {
				_ = os.Setenv(key, original[key])
			} else {
				_ = os.Unsetenv(key)
			}
		}
	})

	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("failed to unset %s: %v", key, err)
		}
	}
}

func TestConfigValidate(t *testing.T) {
	cfg := Config{
		HTTPAddr:        ":8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}

	err := cfg.Validate()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestConfigValidateInvalid(t *testing.T) {
	tests := []struct {
		name          string
		cfg           Config
		expectedError []string
	}{
		{
			name:          "empty HTTP address",
			expectedError: []string{"PULSECHECK_HTTP_ADDR"},
			cfg: Config{
				ReadTimeout:     5 * time.Second,
				WriteTimeout:    10 * time.Second,
				IdleTimeout:     60 * time.Second,
				ShutdownTimeout: 10 * time.Second,
			},
		},
		{
			name:          "zero ReadTimeout",
			expectedError: []string{"PULSECHECK_READ_TIMEOUT"},
			cfg: Config{
				HTTPAddr:        ":8080",
				ReadTimeout:     0,
				WriteTimeout:    10 * time.Second,
				IdleTimeout:     60 * time.Second,
				ShutdownTimeout: 10 * time.Second,
			},
		},
		{
			name:          "negative WriteTimeout",
			expectedError: []string{"PULSECHECK_WRITE_TIMEOUT"},
			cfg: Config{
				HTTPAddr:        ":8080",
				ReadTimeout:     5 * time.Second,
				WriteTimeout:    -10 * time.Second,
				IdleTimeout:     60 * time.Second,
				ShutdownTimeout: 10 * time.Second,
			},
		},
		{
			name:          "zero IdleTimeout",
			expectedError: []string{"PULSECHECK_IDLE_TIMEOUT"},
			cfg: Config{
				HTTPAddr:        ":8080",
				ReadTimeout:     5 * time.Second,
				WriteTimeout:    10 * time.Second,
				IdleTimeout:     0,
				ShutdownTimeout: 10 * time.Second,
			},
		},
		{
			name:          "negative ShutdownTimeout",
			expectedError: []string{"PULSECHECK_SHUTDOWN_TIMEOUT"},
			cfg: Config{
				HTTPAddr:        ":8080",
				ReadTimeout:     5 * time.Second,
				WriteTimeout:    10 * time.Second,
				IdleTimeout:     60 * time.Second,
				ShutdownTimeout: -1 * time.Second,
			},
		},
		{
			name: "multiple invalid fields",
			expectedError: []string{
				"PULSECHECK_HTTP_ADDR",
				"PULSECHECK_READ_TIMEOUT",
				"PULSECHECK_WRITE_TIMEOUT",
			},
			cfg: Config{
				ReadTimeout:  0,
				WriteTimeout: -10 * time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()

			if err == nil {
				t.Fatal("expected validation error, got nil")
			}

			for _, expected := range tt.expectedError {
				if !strings.Contains(err.Error(), expected) {
					t.Errorf(
						"expected error containing %q, got %q",
						expected,
						err.Error(),
					)
				}
			}
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	unsetPulsecheckEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := Config{
		HTTPAddr:        ":8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}

	if cfg != expected {
		t.Fatalf("expected %+v, got %+v", expected, cfg)
	}
}

func TestLoadCustomValues(t *testing.T) {
	t.Setenv("PULSECHECK_HTTP_ADDR", ":9090")
	t.Setenv("PULSECHECK_READ_TIMEOUT", "3s")
	t.Setenv("PULSECHECK_WRITE_TIMEOUT", "7s")
	t.Setenv("PULSECHECK_IDLE_TIMEOUT", "30s")
	t.Setenv("PULSECHECK_SHUTDOWN_TIMEOUT", "15s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := Config{
		HTTPAddr:        ":9090",
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    7 * time.Second,
		IdleTimeout:     30 * time.Second,
		ShutdownTimeout: 15 * time.Second,
	}

	if cfg != expected {
		t.Fatalf("expected %+v, got %+v", expected, cfg)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	tests := []struct {
		name          string
		env           string
		value         string
		expectedError string
	}{
		{
			name:          "invalid read timeout",
			env:           "PULSECHECK_READ_TIMEOUT",
			value:         "abc",
			expectedError: "PULSECHECK_READ_TIMEOUT",
		},
		{
			name:          "empty HTTP address",
			env:           "PULSECHECK_HTTP_ADDR",
			value:         "",
			expectedError: "PULSECHECK_HTTP_ADDR",
		},
		{
			name:          "zero read timeout",
			env:           "PULSECHECK_READ_TIMEOUT",
			value:         "0s",
			expectedError: "PULSECHECK_READ_TIMEOUT",
		},
		{
			name:          "negative write timeout",
			env:           "PULSECHECK_WRITE_TIMEOUT",
			value:         "-5s",
			expectedError: "PULSECHECK_WRITE_TIMEOUT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetPulsecheckEnv(t)
			t.Setenv(tt.env, tt.value)

			_, err := Load()

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if !strings.Contains(err.Error(), tt.expectedError) {
				t.Fatalf(
					"expected error containing %q, got %q",
					tt.expectedError,
					err.Error(),
				)
			}
		})
	}
}
