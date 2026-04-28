package crn

import (
	"encoding/json"
	"testing"
)

func TestNew(t *testing.T) {
	c := New("ibm", "public")

	if c.Scheme != "crn" {
		t.Errorf("Scheme = %q, want %q", c.Scheme, "crn")
	}
	if c.Version != "v1" {
		t.Errorf("Version = %q, want %q", c.Version, "v1")
	}
	if c.CName != "ibm" {
		t.Errorf("CName = %q, want %q", c.CName, "ibm")
	}
	if c.CType != "public" {
		t.Errorf("CType = %q, want %q", c.CType, "public")
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantErr   error
		checkFunc func(*testing.T, CRN)
	}{
		{
			name:    "empty string",
			input:   "",
			wantErr: nil,
			checkFunc: func(t *testing.T, c CRN) {
				if c.Scheme != "" {
					t.Errorf("Expected empty CRN for empty input")
				}
			},
		},
		{
			name:    "valid CRN with account scope",
			input:   "crn:v1:ibm:public:iam:us-south:a/123456::policy:policy-id",
			wantErr: nil,
			checkFunc: func(t *testing.T, c CRN) {
				if c.Scheme != "crn" {
					t.Errorf("Scheme = %q, want crn", c.Scheme)
				}
				if c.Version != "v1" {
					t.Errorf("Version = %q, want v1", c.Version)
				}
				if c.CName != "ibm" {
					t.Errorf("CName = %q, want ibm", c.CName)
				}
				if c.CType != "public" {
					t.Errorf("CType = %q, want public", c.CType)
				}
				if c.ServiceName != "iam" {
					t.Errorf("ServiceName = %q, want iam", c.ServiceName)
				}
				if c.Region != "us-south" {
					t.Errorf("Region = %q, want us-south", c.Region)
				}
				if c.ScopeType != "a" {
					t.Errorf("ScopeType = %q, want a", c.ScopeType)
				}
				if c.Scope != "123456" {
					t.Errorf("Scope = %q, want 123456", c.Scope)
				}
				if c.ResourceType != "policy" {
					t.Errorf("ResourceType = %q, want policy", c.ResourceType)
				}
				if c.Resource != "policy-id" {
					t.Errorf("Resource = %q, want policy-id", c.Resource)
				}
			},
		},
		{
			name:    "valid CRN with global scope",
			input:   "crn:v1:ibm:public:iam:global:global::role:admin",
			wantErr: nil,
			checkFunc: func(t *testing.T, c CRN) {
				if c.Scope != "global" {
					t.Errorf("Scope = %q, want global", c.Scope)
				}
				if c.ScopeType != "" {
					t.Errorf("ScopeType = %q, want empty", c.ScopeType)
				}
			},
		},
		{
			name:    "malformed CRN - wrong number of segments",
			input:   "crn:v1:ibm:public",
			wantErr: ErrMalformedCRN,
		},
		{
			name:    "malformed CRN - wrong scheme",
			input:   "urn:v1:ibm:public:iam:us-south:a/123456::policy:policy-id",
			wantErr: ErrMalformedCRN,
		},
		{
			name:    "malformed scope",
			input:   "crn:v1:ibm:public:iam:us-south:invalid::policy:policy-id",
			wantErr: ErrMalformedScope,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Parse(tt.input)
			if err != tt.wantErr {
				t.Errorf("Parse(%q) error = %v, want %v", tt.input, err, tt.wantErr)
				return
			}
			if tt.checkFunc != nil && err == nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func TestCRNString(t *testing.T) {
	c := CRN{
		Scheme:          "crn",
		Version:         "v1",
		CName:           "ibm",
		CType:           "public",
		ServiceName:     "iam",
		Region:          "us-south",
		ScopeType:       "a",
		Scope:           "123456",
		ServiceInstance: "",
		ResourceType:    "policy",
		Resource:        "policy-id",
	}

	expected := "crn:v1:ibm:public:iam:us-south:a/123456::policy:policy-id"
	result := c.String()
	if result != expected {
		t.Errorf("String() = %q, want %q", result, expected)
	}
}

func TestScopeSegment(t *testing.T) {
	tests := []struct {
		name      string
		scopeType string
		scope     string
		expected  string
	}{
		{
			name:      "with scope type",
			scopeType: "a",
			scope:     "123456",
			expected:  "a/123456",
		},
		{
			name:      "without scope type",
			scopeType: "",
			scope:     "global",
			expected:  "global",
		},
		{
			name:      "empty scope",
			scopeType: "",
			scope:     "",
			expected:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := CRN{ScopeType: tt.scopeType, Scope: tt.scope}
			result := c.ScopeSegment()
			if result != tt.expected {
				t.Errorf("ScopeSegment() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestCRNJSONMarshal(t *testing.T) {
	c := CRN{
		Scheme:       "crn",
		Version:      "v1",
		CName:        "ibm",
		CType:        "public",
		ServiceName:  "iam",
		Region:       "us-south",
		ScopeType:    "a",
		Scope:        "123456",
		ResourceType: "policy",
		Resource:     "policy-id",
	}

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	expected := `"crn:v1:ibm:public:iam:us-south:a/123456::policy:policy-id"`
	if string(data) != expected {
		t.Errorf("Marshal() = %s, want %s", string(data), expected)
	}
}

func TestCRNJSONUnmarshal(t *testing.T) {
	input := `"crn:v1:ibm:public:iam:us-south:a/123456::policy:policy-id"`

	var c CRN
	err := json.Unmarshal([]byte(input), &c)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if c.Scheme != "crn" {
		t.Errorf("Scheme = %q, want crn", c.Scheme)
	}
	if c.ServiceName != "iam" {
		t.Errorf("ServiceName = %q, want iam", c.ServiceName)
	}
	if c.Resource != "policy-id" {
		t.Errorf("Resource = %q, want policy-id", c.Resource)
	}
}

func TestCRNJSONUnmarshalError(t *testing.T) {
	// Invalid JSON
	input := `not-valid-json`
	var c CRN
	err := json.Unmarshal([]byte(input), &c)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}
