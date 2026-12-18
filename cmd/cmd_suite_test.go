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
	// ENVP_CONFIG wins over configFileName, so a value from the developer's
	// shell would point every spec at the wrong file
	Expect(os.Unsetenv("ENVP_CONFIG")).To(Succeed())
})
