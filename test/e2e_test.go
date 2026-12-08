//go:build e2e
// +build e2e

package test

import (
	"fmt"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/gruntwork-io/terratest/modules/k8s"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	defaultResourcesPath = "./testdata/default.yaml"
	cronjobResourcesPath = "./testdata/cronjob.yaml"
	daemonResourcesPath  = "./testdata/daemon.yaml"
	cronJobNamespace     = "cron"
	daemonNamespace      = "daemon"
	ctMonitorLabel       = "app.kubernetes.io/name=ct-monitor"
	postfixLabel         = "app.kubernetes.io/name=postfix"
)

func getConfigPath() string {
	usr, err := user.Current()
	Expect(err).NotTo(HaveOccurred())
	return filepath.Join(usr.HomeDir, ".kube", "config")
}

var _ = Describe("ct-monitor", func() {
	kubectlOpts := k8s.NewKubectlOptions("kind-ct-monitor-kindtest", getConfigPath(), "default")
	cronKubectlOpts := k8s.NewKubectlOptions("kind-ct-monitor-kindtest", getConfigPath(), cronJobNamespace)
	daemonKubectlOpts := k8s.NewKubectlOptions("kind-ct-monitor-kindtest", getConfigPath(), daemonNamespace)

	suspendCronjob := func() {
		status := strconv.FormatBool(true)
		By(fmt.Sprintf("setting cronjob suspend status to %s", status))
		k8s.RunKubectlContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, "-n", cronJobNamespace, "patch", "cronjobs", "ct-monitor", "-p", fmt.Sprintf("{\"spec\": {\"suspend\": %s }}", status))
	}

	triggerJob := func() {
		By("triggering job from cronjob")
		jobName := fmt.Sprintf("ct-monitor-%s", uuid.New().String())
		k8s.RunKubectlContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, "-n", cronJobNamespace, "create", "job", "--from=cronjob/ct-monitor", jobName)
	}

	checkLogOutput := func(namespace, label string, contains, notContains []string) {
		out, err := k8s.RunKubectlAndGetOutputContextE(GinkgoT(), GinkgoT().Context(), kubectlOpts, "-n", namespace, "logs", "-l", label)
		Expect(err).NotTo(HaveOccurred())
		for _, contain := range contains {
			Expect(out).To(ContainSubstring(contain))
		}
		for _, notContain := range notContains {
			Expect(out).NotTo(ContainSubstring(notContain))
		}
	}

	BeforeEach(func() {
		k8s.KubectlApplyContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, defaultResourcesPath)
		_ = k8s.CreateNamespaceContextE(GinkgoT(), GinkgoT().Context(), kubectlOpts, cronJobNamespace)
		_ = k8s.CreateNamespaceContextE(GinkgoT(), GinkgoT().Context(), kubectlOpts, daemonNamespace)

		postfixListOpts := metav1.ListOptions{
			LabelSelector: postfixLabel,
		}
		k8s.WaitUntilNumPodsCreatedContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, postfixListOpts, 1, 5, 10*time.Second)
		postfixPods := k8s.ListPodsContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, postfixListOpts)
		for _, pod := range postfixPods {
			k8s.WaitUntilPodAvailableContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, pod.Name, 10, 10*time.Second)
		}
	})

	AfterEach(func() {
		k8s.KubectlDeleteContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, defaultResourcesPath)
		_ = k8s.KubectlDeleteContextE(GinkgoT(), GinkgoT().Context(), cronKubectlOpts, cronjobResourcesPath)
		_ = k8s.KubectlDeleteContextE(GinkgoT(), GinkgoT().Context(), daemonKubectlOpts, daemonResourcesPath)
	})

	It("should run cronjob", func() {
		By("applying cronjob resources")
		k8s.KubectlApplyContext(GinkgoT(), GinkgoT().Context(), cronKubectlOpts, cronjobResourcesPath)
		suspendCronjob()
		triggerJob()

		By("listing pods")
		ctMonitorListOpts := metav1.ListOptions{
			FieldSelector: "status.phase==Succeeded",
			LabelSelector: ctMonitorLabel,
		}

		k8s.WaitUntilNumPodsCreatedContext(GinkgoT(), GinkgoT().Context(), cronKubectlOpts, ctMonitorListOpts, 1, 10, 10*time.Second)

		By("ensuring email report has been sent")
		checkLogOutput(cronJobNamespace, ctMonitorLabel, nil, []string{"error"})
		checkLogOutput("default", postfixLabel, []string{"from=", "removed"}, nil)

		triggerJob()

		By("checking for new pod")
		k8s.WaitUntilNumPodsCreatedContext(GinkgoT(), GinkgoT().Context(), cronKubectlOpts, ctMonitorListOpts, 2, 10, 10*time.Second)

		By("making sure positions file has been used")
		checkLogOutput(cronJobNamespace, ctMonitorLabel, []string{"no new issuances observed"}, []string{"error"})
	})

	It("should run daemon", func() {
		By("applying daemon resources")
		k8s.KubectlApplyContext(GinkgoT(), GinkgoT().Context(), daemonKubectlOpts, daemonResourcesPath)

		By("listing pods")
		ctMonitorListOpts := metav1.ListOptions{
			FieldSelector: "status.phase==Running",
			LabelSelector: ctMonitorLabel,
		}

		k8s.WaitUntilNumPodsCreatedContext(GinkgoT(), GinkgoT().Context(), daemonKubectlOpts, ctMonitorListOpts, 1, 10, 10*time.Second)

		By("ensuring metrics are available")
		Eventually(func() error {
			out := k8s.ExecPodContext(GinkgoT(), GinkgoT().Context(), kubectlOpts, "ubuntu", "ubuntu", "curl", "-s", "http://ct-monitor.daemon.svc.cluster.local:8080/metrics")
			if !strings.Contains(out, "ct_monitor_certificates") {
				return fmt.Errorf("metrics not available")
			}
			return nil
		}).Should(Succeed())

		By("ensuring API is available")
		checkLogOutput(daemonNamespace, ctMonitorLabel, []string{"starting server", "api", "daemon mode"}, []string{"error"})

		By("ensuring email report has been sent")
		checkLogOutput("default", postfixLabel, []string{"from=", "removed"}, nil)

		By("ensure scans run periodically")
		Eventually(func() error {
			out, err := k8s.RunKubectlAndGetOutputContextE(GinkgoT(), GinkgoT().Context(), kubectlOpts, "-n", daemonNamespace, "logs", "-l", ctMonitorLabel)
			if err != nil {
				return err
			}
			if !strings.Contains(out, "no new issuances observed") {
				return fmt.Errorf("scans not running periodically")
			}
			return nil
		}).Should(Succeed())
	})
})
