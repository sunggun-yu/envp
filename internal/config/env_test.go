package config

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	testDataEnvs = Envs{
		&Env{Name: "VAR_C", Value: "VAL_C"},
		&Env{Name: "VAR_A", Value: "VAL_A"},
		&Env{Name: "VAR_D", Value: "VAL_D"},
		&Env{Name: "VAR_B", Value: "VAL_B"},
	}

	testDataEnvMap = map[string]string{
		"VAR_A": "VAL_A",
		"VAR_B": "VAL_B",
		"VAR_C": "VAL_C",
		"VAR_D": "VAL_D",
	}
)

// test String() method and SortEnv
func TestEnv(t *testing.T) {
	envs := testDataEnvs
	// sort
	SortEnv(envs)

	// data must be sorted in key
	// Env should return string in VAR=VAL format
	// Envs should return comma separated string
	expected := "VAR_A=VAL_A,VAR_B=VAL_B,VAR_C=VAL_C,VAR_D=VAL_D"
	actual := envs.String()
	if expected != actual {
		t.Error("Not meet expectation", expected, "-", actual)
	}
}

func TestParseEnvFlag(t *testing.T) {
	tests := []struct {
		in        string
		wantName  string
		wantValue string
		wantErr   bool
	}{
		{in: "K=v", wantName: "K", wantValue: "v"},
		{in: "K=a=b", wantName: "K", wantValue: "a=b"},
		{in: "TOKEN=dGVzdA==", wantName: "TOKEN", wantValue: "dGVzdA=="},
		{in: "URL=https://x.io/?a=1&b=2", wantName: "URL", wantValue: "https://x.io/?a=1&b=2"},
		{in: "K=", wantName: "K", wantValue: ""},
		{in: "K= spaced ", wantName: "K", wantValue: " spaced "},
		{in: " K =v", wantName: "K", wantValue: "v"},
		{in: "K", wantErr: true},
		{in: "not:valid", wantErr: true},
		{in: " ", wantErr: true},
		{in: "", wantErr: true},
		{in: "=v", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			name, value, err := ParseEnvFlag(tt.in)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), fmt.Sprintf("%q", tt.in))
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantName, name)
			assert.Equal(t, tt.wantValue, value)
		})
	}
}

func TestParseEnvFlagToMap(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    map[string]string
		wantErr bool
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: nil},
		{name: "valid", in: []string{"VAR_A=VAL_A", "VAR_B=a=b"}, want: map[string]string{"VAR_A": "VAL_A", "VAR_B": "a=b"}},
		{name: "last value wins", in: []string{"K=1", "K=2"}, want: map[string]string{"K": "2"}},
		{name: "invalid entry is an error", in: []string{"VAR_A=VAL_A", "something_not_valid"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEnvFlagToMap(tt.in)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseEnvFlagToEnv(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    []string
		wantErr bool
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: nil},
		{name: "sorted by name", in: []string{"VAR_B=2", "VAR_A=1=1"}, want: []string{"VAR_A=1=1", "VAR_B=2"}},
		{name: "invalid entry is an error", in: []string{"VAR_A=1", " "}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEnvFlagToEnv(tt.in)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			if tt.want == nil {
				assert.Nil(t, got)
				return
			}
			assert.Equal(t, tt.want, got.Strings())
		})
	}
}

// test MapToEnv func
func TestMapToEnv(t *testing.T) {
	testData := testDataEnvMap
	expected := testDataEnvs
	// sort. MapToEnv sort the result. so expected should be sorted
	SortEnv(expected)
	actual := MapToEnv(testData)
	if !reflect.DeepEqual(expected, actual) {
		t.Error("Not meet expectation", expected, "-", actual)
	}
}

// TestEnvsStrings tests Strings func in Envs
func TestEnvsStrings(t *testing.T) {

	expected := []string{"VAR_C=VAL_C", "VAR_A=VAL_A", "VAR_D=VAL_D", "VAR_B=VAL_B"}
	assert.ElementsMatch(t, expected, testDataEnvs.Strings())
}

// TestEnvsAddEnv tests AddEnv func in Envs
func TestEnvsAddEnv(t *testing.T) {

	expected := []string{"VAR_1=VAL_1", "VAR_2=VAL_2", "VAR_3=VAL_3"}

	actual := Envs{}
	actual.AddEnv("VAR_1", "VAL_1")
	actual.AddEnv("VAR_2", "VAL_2")
	actual.AddEnv("VAR_3", "VAL_3")

	assert.ElementsMatch(t, expected, actual.Strings())
}
