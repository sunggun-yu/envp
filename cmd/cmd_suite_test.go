package cmd

import (
	"os"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestCmd(t *testing.T) {
	RegisterFailHandler(Fail)
	// specs wait for real envp processes. the default of 1s is too short
	// under -race on a busy CI runner
	SetDefaultEventuallyTimeout(30 * time.Second)
	RunSpecs(t, "Cmd Suite")
}

// set configFileName as test data
var _ = BeforeSuite(func() {
	configFileName = "../testdata/config.yaml"
})

// TestMain clears variables from the developer's shell before any test runs,
// including plain Go tests and code in Ginkgo container bodies, which run
// before BeforeSuite
func TestMain(m *testing.M) {
	// ENVP_CONFIG wins over configFileName, so a value from the developer's
	// shell would point every test at the wrong file. envConfig was read
	// from it when the package loaded
	_ = os.Unsetenv("ENVP_CONFIG")
	envConfig = ""
	// specs and the golden file expect these unset. ENVP_PROFILE is set when
	// the tests run inside an envp shell
	for _, v := range goldenVars {
		_ = os.Unsetenv(v)
	}
	os.Exit(m.Run())
}

// in-process commands export ENVP_CONFIG for the processes they start. clear
// it after each spec, so specs that run the binary with os.Environ() don't
// inherit a config chosen by an earlier spec
var _ = AfterEach(func() {
	Expect(os.Unsetenv("ENVP_CONFIG")).To(Succeed())
})
