package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

// in-process spec, so coverage counts the command itself
var _ = Describe("config path", func() {
	It("prints the resolved config file on stdout", func() {
		path := filepath.Join(GinkgoT().TempDir(), "config.yaml")
		Expect(os.WriteFile(path, []byte("profiles: {}\n"), 0o600)).To(Succeed())
		var stdout, stderr strings.Builder
		rootCmd.SetOut(&stdout)
		rootCmd.SetErr(&stderr)
		rootCmd.SetArgs([]string{"config", "path", "--config", path})
		DeferCleanup(func() {
			rootCmd.SetOut(nil)
			rootCmd.SetErr(nil)
			rootCmd.SetArgs(nil)
			configFlag = ""
		})
		Expect(rootCmd.Execute()).To(Succeed())
		Expect(stdout.String()).To(Equal(path + "\n"))
		Expect(stderr.String()).To(BeEmpty())
	})
})

// These specs run the real binary with a HOME that has no config, so every
// profile they find must come from the file named by --config or ENVP_CONFIG
var _ = Describe("selecting the config file", Ordered, func() {
	var (
		binPath  string
		home     string
		dir      string
		fileA    string
		fileB    string
		extraEnv []string
	)

	run := func(args ...string) *gexec.Session {
		c := exec.Command(binPath, args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+home, "NO_COLOR=1")
		c.Env = append(c.Env, extraEnv...)
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit())
		return session
	}
	out := func(s *gexec.Session) string { return strings.TrimSpace(string(s.Out.Contents())) }

	BeforeAll(func() {
		var err error
		binPath, err = gexec.Build("github.com/sunggun-yu/envp")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(gexec.CleanupBuildArtifacts)

		home = GinkgoT().TempDir()
		// resolve symlinks such as /var -> /private/var on macOS, since envp
		// reports the absolute path it opened
		dir, err = filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		fileA = filepath.Join(dir, "a.yaml")
		fileB = filepath.Join(dir, "b.yaml")
		Expect(os.WriteFile(fileA, []byte("profiles:\n  only-in-a:\n    env:\n      - name: FROM\n        value: a\n"), 0o600)).To(Succeed())
		Expect(os.WriteFile(fileB, []byte("profiles:\n  only-in-b:\n    env:\n      - name: FROM\n        value: b\n"), 0o600)).To(Succeed())
	})

	BeforeEach(func() { extraEnv = nil })

	It("reads the file given with --config", func() {
		s := run("--config", fileA, "list")
		Expect(s.ExitCode()).To(Equal(0))
		Expect(out(s)).To(Equal("only-in-a"))
	})

	It("accepts -c after the subcommand", func() {
		s := run("list", "-c", fileB)
		Expect(s.ExitCode()).To(Equal(0))
		Expect(out(s)).To(Equal("only-in-b"))
	})

	It("reads the file named by ENVP_CONFIG", func() {
		extraEnv = []string{"ENVP_CONFIG=" + fileB}
		s := run("list")
		Expect(s.ExitCode()).To(Equal(0))
		Expect(out(s)).To(Equal("only-in-b"))
	})

	It("prefers --config over ENVP_CONFIG", func() {
		extraEnv = []string{"ENVP_CONFIG=" + fileB}
		s := run("-c", fileA, "list")
		Expect(out(s)).To(Equal("only-in-a"))
	})

	It("resolves a relative --config against the working directory", func() {
		s := run("-c", "a.yaml", "config", "path")
		Expect(s.ExitCode()).To(Equal(0))
		Expect(out(s)).To(Equal(fileA))
	})

	DescribeTable("config path prints the resolved file on stdout",
		func(args []string, env []string, want func() string) {
			extraEnv = env
			s := run(args...)
			Expect(s.ExitCode()).To(Equal(0))
			Expect(out(s)).To(Equal(want()))
			Expect(s.Err.Contents()).To(BeEmpty())
		},
		Entry("default", []string{"config", "path"}, nil,
			func() string { return filepath.Join(home, ".config", "envp", "config.yaml") }),
		Entry("flag", []string{"config", "path", "--config", "b.yaml"}, nil,
			func() string { return fileB }),
		Entry("ENVP_CONFIG", []string{"config", "path"}, []string{"ENVP_CONFIG=a.yaml"},
			func() string { return fileA }),
	)

	It("passes ENVP_CONFIG to the command, so a nested envp reads the same file", func() {
		s := run("-c", "a.yaml", "only-in-a", "--", "sh", "-c", `printf '%s\n' "$ENVP_CONFIG"; "$0" list`, binPath)
		Expect(s.ExitCode()).To(Equal(0))
		lines := strings.Split(out(s), "\n")
		Expect(lines).To(HaveLen(2))
		Expect(lines[0]).To(Equal(fileA))
		Expect(strings.TrimSpace(lines[1])).To(Equal("only-in-a"))
	})

	It("passes the selected config to a nested envp inside an env value", func() {
		nested := filepath.Join(dir, "nested.yaml")
		Expect(os.WriteFile(nested, []byte(`profiles:
  inner:
    env:
      - name: V
        value: from-nested
  outer:
    env:
      - name: NESTED
        value: $(`+binPath+` inner -- sh -c 'printf %s "$V"')
`), 0o600)).To(Succeed())
		s := run("--config", nested, "outer", "--", "sh", "-c", `printf '%s' "$NESTED"`)
		Expect(s.ExitCode()).To(Equal(0))
		Expect(out(s)).To(Equal("from-nested"))
	})

	DescribeTable("fails without creating the file when an explicit path does not exist",
		func(args []string, env []string) {
			extraEnv = env
			s := run(args...)
			Expect(s.ExitCode()).To(Equal(1))
			Expect(string(s.Err.Contents())).To(ContainSubstring("taem.yaml does not exist"))
			Expect(s.Out.Contents()).To(BeEmpty())
			Expect(filepath.Join(dir, "taem.yaml")).NotTo(BeAnExistingFile())
		},
		Entry("--config", []string{"--config", "taem.yaml", "list"}, nil),
		Entry("ENVP_CONFIG", []string{"list"}, []string{"ENVP_CONFIG=taem.yaml"}),
	)

	DescribeTable("a missing explicit path only fails commands that need the config",
		func(args []string, code int, stdout string) {
			extraEnv = []string{"ENVP_CONFIG=taem.yaml"}
			s := run(args...)
			Expect(s.ExitCode()).To(Equal(code))
			if stdout != "" {
				Expect(out(s)).To(Equal(strings.ReplaceAll(stdout, "<dir>", dir)))
			}
			if code == 0 {
				Expect(s.Err.Contents()).To(BeEmpty())
			} else {
				Expect(string(s.Err.Contents())).To(ContainSubstring("taem.yaml does not exist"))
			}
			Expect(filepath.Join(dir, "taem.yaml")).NotTo(BeAnExistingFile())
		},
		Entry("version", []string{"version"}, 0, ""),
		Entry("completion", []string{"completion", "zsh"}, 0, ""),
		Entry("help", []string{"help"}, 0, ""),
		Entry("config path prints the path anyway", []string{"config", "path"}, 1, "<dir>/taem.yaml"),
		Entry("run", []string{"p", "--", "true"}, 1, ""),
	)

	It("still creates the default config when it is missing", func() {
		emptyHome := GinkgoT().TempDir()
		c := exec.Command(binPath, "list")
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+emptyHome)
		s, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(s).Should(gexec.Exit(0))
		Expect(filepath.Join(emptyHome, ".config", "envp", "config.yaml")).To(BeAnExistingFile())
	})

	It("lets a profile override ENVP_CONFIG", func() {
		override := filepath.Join(dir, "override.yaml")
		Expect(os.WriteFile(override, []byte("profiles:\n  p:\n    env:\n      - name: ENVP_CONFIG\n        value: "+fileB+"\n"), 0o600)).To(Succeed())
		s := run("-c", override, "p", "--", "sh", "-c", `printf '%s' "$ENVP_CONFIG"`)
		Expect(s.ExitCode()).To(Equal(0))
		Expect(out(s)).To(Equal(fileB))
	})
})
