package cmd

import (
	"bytes"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("List", func() {
	var stdout, stderr bytes.Buffer
	var err error

	// run in BeforeEach, not the container body: container bodies run while
	// Ginkgo builds the tree, before the suite has set up its config
	BeforeEach(func() {
		stdout.Reset()
		stderr.Reset()
		configFileName = "../testdata/config.yaml"
		cmd := listCommand()
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		cmd.SetArgs([]string{})
		err = cmd.Execute()
	})

	When("execute the list command", func() {
		It("should not return error", func() {
			Expect(err).ToNot(HaveOccurred())
			Expect(stderr.String()).To(BeEmpty())
		})

		It("should return list of profiles", func() {
			Expect(stdout.String()).ToNot(BeEmpty())
		})
	})
})
