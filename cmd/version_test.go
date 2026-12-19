package cmd

import (
	"bytes"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Version", func() {
	var stdout, stderr bytes.Buffer
	var err error
	version := "my version"

	// run in BeforeEach, not the container body, which runs while Ginkgo
	// builds the tree
	BeforeEach(func() {
		stdout.Reset()
		stderr.Reset()
		SetVersion(version)
		cmd := versionCommand()
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		cmd.SetArgs([]string{})
		err = cmd.Execute()
	})

	When("execute the version command", func() {
		It("should not return error", func() {
			Expect(err).ToNot(HaveOccurred())
			Expect(stderr.String()).To(BeEmpty())
		})

		It("should return same version that was set to root command", func() {
			Expect(stdout.String()).ToNot(BeEmpty())
			Expect(stdout.String()).To(ContainSubstring(version))
		})
	})
})
