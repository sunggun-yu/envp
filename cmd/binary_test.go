package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
)

// These specs build the real envp binary and run it as a separate process,
// without injecting any output buffers. They catch problems that in-process
// specs using cmd.SetOut can't see, such as output going to the wrong stream.
var _ = Describe("envp binary", Ordered, func() {
	var (
		binPath string
		home    string
	)

	// run executes the envp binary with HOME pointing at a temporary config
	run := func(args ...string) *gexec.Session {
		c := exec.Command(binPath, args...)
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+home, "NO_COLOR=1")
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit())
		return session
	}

	BeforeAll(func() {
		var err error
		binPath, err = gexec.Build("github.com/sunggun-yu/envp")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(gexec.CleanupBuildArtifacts)

		home = GinkgoT().TempDir()
		configDir := filepath.Join(home, ".config", "envp")
		Expect(os.MkdirAll(configDir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(binaryTestConfig), 0o600)).To(Succeed())
	})

	It("prints the profile list on stdout", func() {
		session := run("list")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out).To(gbytes.Say(`docker`))
		Expect(session.Err.Contents()).To(BeEmpty())
	})

	It("prints show output on stdout", func() {
		session := run("show", "docker")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out).To(gbytes.Say(`# profile: docker`))
		Expect(session.Out).To(gbytes.Say(`DOCKER_HOST=`))
		Expect(session.Err.Contents()).To(BeEmpty())
	})

	It("prints export lines on stdout", func() {
		session := run("show", "docker", "--export")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out).To(gbytes.Say(`export DOCKER_HOST=`))
		Expect(session.Err.Contents()).To(BeEmpty())
	})

	// evalIn runs a shell script that has $ENVP set to the envp binary
	evalIn := func(script string) string {
		c := exec.Command("/bin/sh", "-c", script)
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+home, "NO_COLOR=1", "ENVP="+binPath, "SOME_VAR=expanded")
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit(0))
		return string(session.Out.Contents())
	}

	DescribeTable("export works with eval in a real shell",
		func(script, expected string) {
			Expect(evalIn(script)).To(Equal(expected))
		},
		Entry("quoted eval", `eval "$("$ENVP" show docker --export)"; printf '%s' "$DOCKER_HOST"`, "ssh://meow@192.168.1.40"),
		Entry("unquoted eval", `eval $("$ENVP" show docker --export); printf '%s' "$DOCKER_HOST"`, "ssh://meow@192.168.1.40"),
		Entry("keeps every variable", `eval "$("$ENVP" show values --export)"; printf '%s|%s' "$FIRST" "$SECOND"`, "one|two"),
		Entry("keeps spaces and globs", `eval "$("$ENVP" show values --export)"; printf '%s' "$SPACES"`, "hello   world *"),
		Entry("keeps double quotes", `eval "$("$ENVP" show values --export)"; printf '%s' "$QUOTED"`, `say "hi"`),
		Entry("expands variables", `eval "$("$ENVP" show values --export)"; printf '%s' "$REF"`, "expanded/x"),
	)

	It("reports a broken config without printing its values", func() {
		broken := GinkgoT().TempDir()
		dir := filepath.Join(broken, ".config", "envp")
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("profiles:\n  a:\n    env:\n      - name: TOKEN\n        value: FAKE-SECRET-MARKER\n      - name: Y\n       value: broken\n"), 0o600)).To(Succeed())
		c := exec.Command(binPath, "list")
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+broken, "NO_COLOR=1")
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit(1))
		Expect(string(session.Err.Contents())).To(MatchRegexp(`^Error: .*config\.yaml:7:8: .+\n$`))
		Expect(string(session.Err.Contents())).NotTo(ContainSubstring("FAKE-SECRET-MARKER"))
		Expect(session.Out.Contents()).To(BeEmpty())
	})

	DescribeTable("add works on a config with a schema modeline or no profiles",
		func(src string, firstLine string) {
			h := GinkgoT().TempDir()
			cfg := filepath.Join(h, "config.yaml")
			Expect(os.WriteFile(cfg, []byte(src), 0o600)).To(Succeed())
			c := exec.Command(binPath, "--config", cfg, "add", "b", "-e", "Y=y")
			c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+h, "NO_COLOR=1")
			session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			b, err := os.ReadFile(cfg)
			Expect(err).NotTo(HaveOccurred())
			if firstLine != "" {
				Expect(strings.SplitN(string(b), "\n", 2)[0]).To(Equal(firstLine))
			}
			Expect(string(b)).To(ContainSubstring("  b:\n"))
		},
		Entry("modeline and profiles", "# yaml-language-server: $schema=https://example.com/s.json\nprofiles:\n  a:\n    desc: a\n", "# yaml-language-server: $schema=https://example.com/s.json"),
		Entry("modeline only", "# yaml-language-server: $schema=s.json\n", "# yaml-language-server: $schema=s.json"),
		Entry("empty file", "", ""),
		Entry("profiles with no value", "profiles:\n", ""),
	)

	DescribeTable("add leaves the default as it was",
		func(src string, wantDefault string) {
			h := GinkgoT().TempDir()
			cfg := filepath.Join(h, "config.yaml")
			Expect(os.WriteFile(cfg, []byte(src), 0o600)).To(Succeed())
			run := func(args ...string) *gexec.Session {
				c := exec.Command(binPath, append([]string{"--config", cfg}, args...)...)
				c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+h, "NO_COLOR=1")
				session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit())
				return session
			}
			Expect(run("add", "b", "-e", "Y=y").ExitCode()).To(Equal(0))

			b, err := os.ReadFile(cfg)
			Expect(err).NotTo(HaveOccurred())
			if wantDefault == "" {
				Expect(string(b)).NotTo(ContainSubstring("default"))
				Expect(string(run("list").Out.Contents())).NotTo(ContainSubstring("*"))
			} else {
				Expect(string(b)).To(ContainSubstring("default: " + wantDefault + "\n"))
			}
			Expect(run("b", "--", "true").ExitCode()).To(Equal(0))
			if wantDefault == "" {
				for _, args := range [][]string{{"--", "true"}, {"start"}, {"show"}} {
					s := run(args...)
					Expect(s.ExitCode()).To(Equal(1), "envp %v", args)
					out := string(s.Err.Contents())
					Expect(out).To(ContainSubstring("Error: no profile given and no default set\n"))
					// the first example names a profile, so the form that just
					// failed is not the first suggestion
					first := ""
					for _, line := range strings.Split(out, "\n") {
						if l := strings.TrimSpace(line); strings.HasPrefix(l, "envp ") {
							first = l
							break
						}
					}
					Expect(first).To(ContainSubstring("profile-name"), "first example of envp %v", args)
				}
			}
		},
		Entry("empty file", "", ""),
		Entry("empty default", "default: \"\"\nprofiles:\n  a:\n    desc: a\n", ""),
		Entry("no default", "profiles:\n  a:\n    desc: a\n", ""),
		Entry("existing default", "default: a\nprofiles:\n  a:\n    desc: a\n", "a"),
	)

	It("passes unquoted numbers and booleans through as written", func() {
		h := GinkgoT().TempDir()
		d := filepath.Join(h, ".config", "envp")
		Expect(os.MkdirAll(d, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(d, "config.yaml"), []byte(`profiles:
  grp:
    nested:
      env:
        - {name: VER, value: 1.30}
        - {name: OCT, value: 0755}
        - {name: TRUE, value: true}
        - {name: HEX, value: 0x1F}
        - {name: NUL, value: null}
`), 0o600)).To(Succeed())
		c := exec.Command(binPath, "grp.nested", "--", "sh", "-c", `printf '%s %s %s %s [%s]' "$VER" "$OCT" "$TRUE" "$HEX" "$NUL"`)
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+h, "NO_COLOR=1")
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit(0))
		Expect(string(session.Out.Contents())).To(Equal("1.30 0755 true 0x1F []"))
	})

	It("prints the version on stdout", func() {
		session := run("version")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out.Contents()).NotTo(BeEmpty())
		Expect(session.Err.Contents()).To(BeEmpty())
	})

	DescribeTable("exits with the command's exit code",
		func(args []string, code int) {
			session := run(args...)
			Expect(session.ExitCode()).To(Equal(code))
			Expect(session.Err.Contents()).NotTo(ContainSubstring("exit status"))
		},
		Entry("success", []string{"docker", "--", "sh", "-c", "exit 0"}, 0),
		Entry("exit 1", []string{"docker", "--", "sh", "-c", "exit 1"}, 1),
		Entry("exit 7", []string{"docker", "--", "sh", "-c", "exit 7"}, 7),
		Entry("exit 255", []string{"docker", "--", "sh", "-c", "exit 255"}, 255),
		Entry("killed by SIGTERM", []string{"docker", "--", "sh", "-c", "kill -TERM $$"}, 128+15),
	)

	It("passes through stdout and stderr of a failing command", func() {
		session := run("docker", "--", "sh", "-c", "echo out; echo err >&2; exit 3")
		Expect(session.ExitCode()).To(Equal(3))
		Expect(string(session.Out.Contents())).To(Equal("out\n"))
		Expect(string(session.Err.Contents())).To(Equal("err\n"))
	})

	It("exits 127 when the command is not found", func() {
		session := run("docker", "--", "envp-command-that-does-not-exist")
		Expect(session.ExitCode()).To(Equal(127))
		Expect(session.Err).To(gbytes.Say(`envp-command-that-does-not-exist`))
	})

	It("exits with the init-script's code and reports it", func() {
		session := run("failing-init", "--", "sh", "-c", "exit 0")
		Expect(session.ExitCode()).To(Equal(4))
		Expect(session.Err).To(gbytes.Say(`init-script`))
	})

	It("exits 1 for envp's own errors", func() {
		session := run("profile-that-does-not-exist", "--", "sh", "-c", "exit 0")
		Expect(session.ExitCode()).To(Equal(1))
	})

	It("exits with the shell's exit code from start", func() {
		c := exec.Command(binPath, "start", "docker")
		c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+home, "NO_COLOR=1", "SHELL=/bin/sh")
		c.Stdin = strings.NewReader("exit 5\n")
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit(5))
	})

	It("adds env values that contain =", func() {
		session := run("add", "with-equals", "-e", "TOKEN=dGVzdA==", "-e", "URL=https://x.io/?a=1&b=2")
		Expect(session.ExitCode()).To(Equal(0))
		session = run("show", "with-equals")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out).To(gbytes.Say(`TOKEN=dGVzdA==`))
		Expect(session.Out).To(gbytes.Say(`URL=https://x\.io/\?a=1&b=2`))
	})

	It("rejects an env value without = and leaves the config unchanged", func() {
		configPath := filepath.Join(home, ".config", "envp", "config.yaml")
		before, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())

		session := run("add", "bad-env", "-e", "NO_EQUALS")
		Expect(session.ExitCode()).To(Equal(1))
		Expect(session.Err).To(gbytes.Say(`NO_EQUALS`))

		session = run("edit", "docker", "-e", "NO_EQUALS")
		Expect(session.ExitCode()).To(Equal(1))

		after, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(after).To(Equal(before))
	})

	It("refuses to delete without a terminal or --yes", func() {
		configPath := filepath.Join(home, ".config", "envp", "config.yaml")
		before, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())

		session := run("delete", "values")
		Expect(session.ExitCode()).To(Equal(1))
		Expect(session.Err).To(gbytes.Say(`--yes`))

		after, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(after).To(Equal(before))
	})

	It("deletes with --yes without asking", func() {
		Expect(run("add", "to-delete", "-e", "A=a").ExitCode()).To(Equal(0))
		session := run("delete", "to-delete", "-y")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out).To(gbytes.Say(`deleted successfully`))
		Expect(run("show", "to-delete").ExitCode()).To(Equal(1))
	})

	DescribeTable("warns on stderr that the default profile is deprecated",
		func(args []string, stdin string, warning string) {
			c := exec.Command(binPath, args...)
			c.Env = append(os.Environ(), "ENVP_CONFIG=", "XDG_CONFIG_HOME=", "HOME="+home, "NO_COLOR=1", "SHELL=/bin/sh")
			c.Stdin = strings.NewReader(stdin)
			session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Err.Contents())).To(ContainSubstring(warning))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("deprecated"))
		},
		Entry("envp -- command", []string{"--", "true"}, "", "the default profile is deprecated"),
		Entry("show", []string{"show"}, "", "the default profile is deprecated"),
		Entry("start", []string{"start"}, "exit 0\n", "the default profile is deprecated"),
		Entry("use", []string{"use", "docker"}, "", "envp use is deprecated"),
	)

	It("does not warn when the profile is named", func() {
		session := run("docker", "--", "true")
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Err.Contents()).To(BeEmpty())
	})

	It("prints the help and exits 0 without arguments", func() {
		session := run()
		Expect(session.ExitCode()).To(Equal(0))
		Expect(session.Out).To(gbytes.Say(`Usage:`))
	})

	It("prints errors on stderr, not stdout", func() {
		session := run("show", "profile-that-does-not-exist")
		Expect(session.ExitCode()).NotTo(Equal(0))
		Expect(session.Out.Contents()).To(BeEmpty())
		Expect(session.Err).To(gbytes.Say(`profile-that-does-not-exist`))
	})
})

const binaryTestConfig = `default: docker
profiles:
  docker:
    desc: docker
    env:
      - name: DOCKER_HOST
        value: ssh://meow@192.168.1.40
  failing-init:
    desc: init-script that fails
    env:
      - name: A
        value: a
    init-script: exit 4
  values:
    desc: values that need quoting
    env:
      - name: FIRST
        value: one
      - name: SECOND
        value: two
      - name: SPACES
        value: "hello   world *"
      - name: QUOTED
        value: 'say "hi"'
      - name: REF
        value: $SOME_VAR/x
`
