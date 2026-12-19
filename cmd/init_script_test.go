package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

// goldenVars are the variables run.golden reports. the suite unsets them, so
// a value from the developer's shell, such as AWS_SDK_LOAD_CONFIG on a machine
// set up for AWS SSO, can't change the result
var goldenVars = []string{"ENVP_PROFILE", "HTTPS_PROXY", "NO_PROXY", "KUBECONFIG", "CLOUD_PROJECT", "CLUSTER_NAME", "EXTRA_ARGS", "RANCHER_URL", "DOCKER_HOST", "A", "B", "AWS_PROFILE", "AWS_DEFAULT_REGION", "AWS_SDK_LOAD_CONFIG", "AWS_ROLE_ARN", "SOURCE_PROFILE", "ACCOUNT_NAME"}

// printEnv is the command each profile runs: it prints the variables the test
// config sets, the file the shared k8s-api-proxy init-script writes, and the
// kubeconfig the fake aws CLI writes for EKS profiles
var printEnv = `for v in ` + strings.Join(goldenVars, " ") + `; do
  eval "val=\${$v-<unset>}"
  echo "$v=$val"
done
f="$HOME/.kube/proxies/${CLOUD_PROJECT}_${CLUSTER_NAME}"
if [ -f "$f" ]; then echo "proxy file: $(cat "$f")"; fi
case "$KUBECONFIG" in */eks-*) if [ -f "$KUBECONFIG" ]; then echo "kubeconfig file: $(cat "$KUBECONFIG")"; fi ;; esac`

// this runs every profile of testdata/integration/config.yaml with its
// init-scripts, through the real binary, and compares stdout, stderr and the
// exit code with testdata/integration/run.golden. the config shares
// init-scripts through anchors, and the scripts read env vars that come from
// the profile and from merged anchors.
//
// the golden file was recorded with the v1.6.0 binary:
//
//	ENVP_BINARY=/path/to/envp-1.6.0 ENVP_UPDATE_GOLDEN=1 go test ./cmd -ginkgo.focus "init-script integration"
var _ = Describe("init-script integration", Ordered, func() {
	var binPath, home, golden, binDir string

	BeforeAll(func() {
		binPath = os.Getenv("ENVP_BINARY")
		if binPath == "" {
			var err error
			binPath, err = gexec.Build("github.com/sunggun-yu/envp")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(gexec.CleanupBuildArtifacts)
		}

		var err error
		golden, err = filepath.Abs("../testdata/integration/run.golden")
		Expect(err).NotTo(HaveOccurred())
		binDir, err = filepath.Abs("../testdata/integration/bin")
		Expect(err).NotTo(HaveOccurred())

		home = GinkgoT().TempDir()
		configDir := filepath.Join(home, ".config", "envp")
		Expect(os.MkdirAll(configDir, 0o755)).To(Succeed())
		config, err := os.ReadFile("../testdata/integration/config.yaml")
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(configDir, "config.yaml"), config, 0o600)).To(Succeed())
	})

	run := func(args ...string) (string, string, int) {
		c := exec.Command(binPath, args...)
		c.Env = append(os.Environ(),
			"ENVP_CONFIG=",
			"XDG_CONFIG_HOME=",
			"HOME="+home,
			"NO_COLOR=1",
			"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		)
		session, err := gexec.Start(c, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(session).Should(gexec.Exit())
		// HOME is a new temp dir on every run
		norm := func(b []byte) string { return strings.ReplaceAll(string(b), home, "$HOME") }
		return norm(session.Out.Contents()), norm(session.Err.Contents()), session.ExitCode()
	}

	It("runs every profile with its init-scripts like the golden file", func() {
		// v1.6.0 printed the list on stderr, so read both
		listOut, listErr, code := run("list")
		Expect(code).To(Equal(0))
		list := listOut + listErr

		var b strings.Builder
		for _, line := range strings.Split(strings.TrimSpace(list), "\n") {
			profile := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
			stdout, stderr, code := run(profile, "--", "sh", "-c", printEnv)
			fmt.Fprintf(&b, "### %s\nexit: %d\n--- stdout\n%s--- stderr\n%s\n", profile, code, stdout, stderr)
		}
		got := b.String()

		if os.Getenv("ENVP_UPDATE_GOLDEN") != "" {
			Expect(os.WriteFile(golden, []byte(got), 0o644)).To(Succeed())
			Skip("updated " + golden)
		}
		want, err := os.ReadFile(golden)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(string(want)))
	})
})
