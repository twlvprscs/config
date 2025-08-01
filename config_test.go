package config

import (
	"errors"
	"os"
	"regexp"
	"testing"
)

// TestWithPrefix tests that the WithPrefix option correctly sets the prefix
func TestWithPrefix(t *testing.T) {
	tests := []struct {
		name     string
		prefix   string
		expected string
	}{
		{
			name:     "empty prefix",
			prefix:   "",
			expected: "",
		},
		{
			name:     "non-empty prefix",
			prefix:   "APP",
			expected: "APP",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := option{}
			WithPrefix(tt.prefix)(&o)
			if o.prefix != tt.expected {
				t.Errorf("WithPrefix(%q) = %q, want %q", tt.prefix, o.prefix, tt.expected)
			}
		})
	}
}

// TestWithConfigs tests that the WithConfigs option correctly adds configs
func TestWithConfigs(t *testing.T) {
	type testConfig struct {
		Value string
	}

	tests := []struct {
		name          string
		configs       []any
		expectedCount int
	}{
		{
			name:          "no configs",
			configs:       []any{},
			expectedCount: 0,
		},
		{
			name:          "single config",
			configs:       []any{&testConfig{}},
			expectedCount: 1,
		},
		{
			name:          "multiple configs",
			configs:       []any{&testConfig{}, &testConfig{}},
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := option{}
			WithConfigs(tt.configs...)(&o)
			if len(o.configs) != tt.expectedCount {
				t.Errorf("WithConfigs() added %d configs, want %d", len(o.configs), tt.expectedCount)
			}
			// Check that the configs are the same objects
			for i, cfg := range tt.configs {
				if o.configs[i] != cfg {
					t.Errorf("WithConfigs() config at index %d is not the expected object", i)
				}
			}
		})
	}
}

// TestWithEnvFiles tests that the WithEnvFiles option correctly adds env files
func TestWithEnvFiles(t *testing.T) {
	tests := []struct {
		name          string
		paths         []string
		expectedPaths []string
	}{
		{
			name:          "no paths",
			paths:         []string{},
			expectedPaths: []string{},
		},
		{
			name:          "single path",
			paths:         []string{".env"},
			expectedPaths: []string{".env"},
		},
		{
			name:          "multiple paths",
			paths:         []string{".env", ".env.local"},
			expectedPaths: []string{".env", ".env.local"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := option{}
			WithEnvFiles(tt.paths...)(&o)
			if len(o.envFiles) != len(tt.expectedPaths) {
				t.Errorf("WithEnvFiles() added %d paths, want %d", len(o.envFiles), len(tt.expectedPaths))
			}
			// Check that the paths are the same
			for i, path := range tt.expectedPaths {
				if o.envFiles[i] != path {
					t.Errorf("WithEnvFiles() path at index %d is %q, want %q", i, o.envFiles[i], path)
				}
			}
		})
	}
}

// TestLoad tests the Load function with various scenarios
func TestLoad(t *testing.T) {
	// Define a test config struct
	type TestConfig struct {
		Required string `envconfig:"REQUIRED" required:"true"`
		Optional string `envconfig:"OPTIONAL" default:"default_value"`
		Prefixed string `envconfig:"PREFIXED" required:"true"`
	}

	// Create a temporary .env file for testing
	tempEnvFile := ".env.test"
	defer func() {
		_ = os.Remove(tempEnvFile)
	}()

	tests := []struct {
		name          string
		setupEnv      func()
		cleanupEnv    func()
		setupFile     func()
		opts          []Option
		expectError   bool
		errorIs       error
		errorContains string
	}{
		{
			name: "successful load from environment",
			setupEnv: func() {
				_ = os.Setenv("REQUIRED", "required_value")
				_ = os.Setenv("TEST_PREFIXED", "prefixed_value")
			},
			cleanupEnv: func() {
				_ = os.Unsetenv("REQUIRED")
				_ = os.Unsetenv("TEST_PREFIXED")
			},
			opts: []Option{
				WithPrefix("TEST"),
				WithConfigs(&TestConfig{}),
			},
			expectError: false,
		},
		{
			name: "successful load from .env file",
			setupFile: func() {
				content := "REQUIRED=required_value\nTEST_PREFIXED=prefixed_value\n"
				_ = os.WriteFile(tempEnvFile, []byte(content), 0644)
			},
			opts: []Option{
				WithPrefix("TEST"),
				WithEnvFiles(tempEnvFile),
				WithConfigs(&TestConfig{}),
			},
			expectError: false,
		},
		{
			name: "missing required environment variable",
			setupEnv: func() {
				_ = os.Unsetenv("REQUIRED")
				_ = os.Setenv("TEST_PREFIXED", "prefixed_value")
			},
			cleanupEnv: func() {
				_ = os.Unsetenv("TEST_PREFIXED")
			},
			opts: []Option{
				WithPrefix("TEST"),
				WithConfigs(&TestConfig{}),
			},
			expectError:   true,
			errorIs:       ErrMissingEnvVar,
			errorContains: "REQUIRED",
		},
		{
			name: "missing prefixed required environment variable",
			setupEnv: func() {
				_ = os.Setenv("REQUIRED", "required_value")
				_ = os.Unsetenv("TEST_PREFIXED")
			},
			cleanupEnv: func() {
				_ = os.Unsetenv("REQUIRED")
			},
			opts: []Option{
				WithPrefix("TEST"),
				WithConfigs(&TestConfig{}),
			},
			expectError:   true,
			errorIs:       ErrMissingEnvVar,
			errorContains: "PREFIXED",
		},
		{
			name: "no configs provided",
			opts: []Option{
				WithPrefix("TEST"),
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			if tt.setupEnv != nil {
				tt.setupEnv()
			}
			if tt.setupFile != nil {
				tt.setupFile()
			}

			// Cleanup
			defer func() {
				if tt.cleanupEnv != nil {
					tt.cleanupEnv()
				}
			}()

			// Test
			err := Load(tt.opts...)

			// Assertions
			if tt.expectError {
				if err == nil {
					t.Errorf("Load() expected error, got nil")
				}
				if tt.errorIs != nil && !errors.Is(err, tt.errorIs) {
					t.Errorf("Load() error = %v, want error type %v", err, tt.errorIs)
				}
				if tt.errorContains != "" && (err == nil || !regexp.MustCompile(tt.errorContains).MatchString(err.Error())) {
					t.Errorf("Load() error = %v, want error containing %q", err, tt.errorContains)
				}
			} else {
				if err != nil {
					t.Errorf("Load() unexpected error: %v", err)
				}
			}
		})
	}
}

// TestRxNamedExtract tests the rxNamedExtract function
func TestRxNamedExtract(t *testing.T) {
	tests := []struct {
		name     string
		rx       *regexp.Regexp
		s        string
		expected map[string]string
	}{
		{
			name:     "no match",
			rx:       regexp.MustCompile(`required key (?P<var>[A-Z0-9_]+) missing value`),
			s:        "some other error message",
			expected: nil,
		},
		{
			name:     "match with named capture group",
			rx:       regexp.MustCompile(`required key (?P<var>[A-Z0-9_]+) missing value`),
			s:        "required key TEST_VAR missing value",
			expected: map[string]string{"var": "TEST_VAR"},
		},
		{
			name:     "match with unnamed capture group",
			rx:       regexp.MustCompile(`required key ([A-Z0-9_]+) missing value`),
			s:        "required key TEST_VAR missing value",
			expected: map[string]string{},
		},
		{
			name:     "match with mixed capture groups",
			rx:       regexp.MustCompile(`required key (?P<var>[A-Z0-9_]+) missing (?:value)`),
			s:        "required key TEST_VAR missing value",
			expected: map[string]string{"var": "TEST_VAR"},
		},
		{
			name:     "multiple named capture groups",
			rx:       regexp.MustCompile(`(?P<prefix>required) key (?P<var>[A-Z0-9_]+) missing value`),
			s:        "required key TEST_VAR missing value",
			expected: map[string]string{"prefix": "required", "var": "TEST_VAR"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := rxNamedExtract(tt.rx, tt.s)

			// Check if both are nil
			if result == nil && tt.expected == nil {
				return
			}

			// Check if one is nil but the other isn't
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("rxNamedExtract() = %v, want %v", result, tt.expected)
				return
			}

			// Check map length
			if len(result) != len(tt.expected) {
				t.Errorf("rxNamedExtract() returned map with %d entries, want %d", len(result), len(tt.expected))
				return
			}

			// Check map contents
			for k, v := range tt.expected {
				if result[k] != v {
					t.Errorf("rxNamedExtract() result[%q] = %q, want %q", k, result[k], v)
				}
			}
		})
	}
}

// TestIntegration tests the integration of all components
func TestIntegration(t *testing.T) {
	// Define a test config struct
	type AppConfig struct {
		DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`
		Port        int    `envconfig:"PORT" default:"8080"`
		Debug       bool   `envconfig:"DEBUG" default:"false"`
	}

	// Create a temporary .env file for testing
	tempEnvFile := ".env.integration"
	defer func() {
		_ = os.Remove(tempEnvFile)
	}()

	// Write test values to the .env file
	envContent := "APP_DATABASE_URL=postgres://user:pass@localhost:5432/db\nAPP_DEBUG=true\n"
	err := os.WriteFile(tempEnvFile, []byte(envContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test .env file: %v", err)
	}

	// Test loading config
	var cfg AppConfig
	err = Load(
		WithPrefix("APP"),
		WithEnvFiles(tempEnvFile),
		WithConfigs(&cfg),
	)

	// Assertions
	if err != nil {
		t.Errorf("Integration test failed with error: %v", err)
	}

	// Check that values were loaded correctly
	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/db" {
		t.Errorf("cfg.DatabaseURL = %q, want %q", cfg.DatabaseURL, "postgres://user:pass@localhost:5432/db")
	}
	if cfg.Port != 8080 {
		t.Errorf("cfg.Port = %d, want %d", cfg.Port, 8080)
	}
	if !cfg.Debug {
		t.Errorf("cfg.Debug = %v, want %v", cfg.Debug, true)
	}
}

// TestErrorHandling tests specific error handling scenarios
func TestErrorHandling(t *testing.T) {
	// Test with invalid environment variable format
	type InvalidConfig struct {
		Value int `envconfig:"VALUE" required:"true"`
	}

	// Set an environment variable with an invalid value for the int type
	_ = os.Setenv("VALUE", "not_an_int")
	defer func() {
		_ = os.Unsetenv("VALUE")
	}()

	var cfg InvalidConfig
	err := Load(WithConfigs(&cfg))

	// The error should not be ErrMissingEnvVar
	if errors.Is(err, ErrMissingEnvVar) {
		t.Errorf("Load() with invalid value returned ErrMissingEnvVar, want different error type")
	}

	// The error should contain information about the parsing error
	if err == nil || !regexp.MustCompile("error processing via envconfig").MatchString(err.Error()) {
		t.Errorf("Load() error = %v, want error containing 'error processing via envconfig'", err)
	}
}
