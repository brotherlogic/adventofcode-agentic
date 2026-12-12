package deployment_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readGoVersion(t *testing.T, goModPath string) string {
	t.Helper()
	data, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", goModPath, err)
	}
	re := regexp.MustCompile(`(?m)^go\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?)\s*$`)
	matches := re.FindSubmatch(data)
	if len(matches) < 2 {
		t.Fatalf("could not find go directive in %s", goModPath)
	}
	return string(matches[1])
}

func assertContainsAll(t *testing.T, file string, content string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(content, want) {
			t.Errorf("%s missing expected substring %q", file, want)
		}
	}
}

func TestDockerfiles(t *testing.T) {
	goVer := readGoVersion(t, filepath.Join("..", "go.mod"))

	cases := []struct {
		name       string
		path       string
		targetPkg  string
		binaryName string
		ports      []string
	}{
		{
			name:       "controller",
			path:       filepath.Join("..", "controller", "Dockerfile"),
			targetPkg:  "./controller",
			binaryName: "/controller",
			ports:      []string{"50051", "8080", "8081"},
		},
		{
			name:       "solver",
			path:       filepath.Join("..", "solver", "Dockerfile"),
			targetPkg:  "./solver",
			binaryName: "/solver",
			ports:      []string{"50052"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := os.ReadFile(tc.path)
			if err != nil {
				t.Fatalf("failed to read %s: %v", tc.path, err)
			}
			content := string(raw)

			assertContainsAll(t, tc.path, content,
				"golang:"+goVer,
				"gcr.io/distroless/static-debian12:nonroot",
				"ARG TARGETOS",
				"ARG TARGETARCH",
				"ARG BUILD_VERSION=dev",
				"CGO_ENABLED=0",
				"go build",
				"-ldflags",
				"-s -w",
				"-X github.com/brotherlogic/adventofcode-agentic/internal/version.BuildVersion=${BUILD_VERSION}",
				tc.targetPkg,
				`ENTRYPOINT ["`+tc.binaryName+`"]`,
			)

			if !strings.Contains(content, "GOOS=${TARGETOS}") && !strings.Contains(content, "GOOS=$TARGETOS") {
				t.Errorf("%s missing GOOS=$TARGETOS or GOOS=${TARGETOS}", tc.path)
			}
			if !strings.Contains(content, "GOARCH=${TARGETARCH}") && !strings.Contains(content, "GOARCH=$TARGETARCH") {
				t.Errorf("%s missing GOARCH=$TARGETARCH or GOARCH=${TARGETARCH}", tc.path)
			}

			for _, p := range tc.ports {
				if !strings.Contains(content, p) {
					t.Errorf("%s missing exposed port %s", tc.path, p)
				}
			}
			if !strings.Contains(content, "EXPOSE ") {
				t.Errorf("%s missing EXPOSE directive", tc.path)
			}
		})
	}
}

func TestKubernetesManifests(t *testing.T) {
	manifests := map[string][]string{
		"kustomization.yaml": {
			"apiVersion: kustomize.config.k8s.io/v1beta1",
			"kind: Kustomization",
			"namespace: adventofcode-agentic",
			"controller-deployment.yaml",
			"controller-service.yaml",
			"controller-servicemonitor.yaml",
			"solver-deployment.yaml",
			"solver-service.yaml",
			"solver-networkpolicy.yaml",
		},
		"controller-deployment.yaml": {
			"apiVersion: apps/v1",
			"kind: Deployment",
			"namespace: adventofcode-agentic",
			"replicas: 1",
			"app: controller",
			`image: ghcr.io/brotherlogic/adventofcode-agentic-controller:0.1.0 # {"$imagepolicy": "flux-system:adventofcode-agentic-controller"}`,
			"--solver-addr=solver:50052",
			"--dry-run-submit=true",
			"--reconcile-interval=30s",
			"--solve-timeout=65s",
			"--max-wrong-answer-retries=5",
			"--max-runtime-retries=3",
			"--web-addr=:8080",
			"name: grpc",
			"containerPort: 50051",
			"name: metrics",
			"containerPort: 8081",
			"name: web",
			"containerPort: 8080",
			"runAsNonRoot: true",
			"allowPrivilegeEscalation: false",
			"readOnlyRootFilesystem: true",
			"- ALL",
			"readinessProbe:",
			"livenessProbe:",
			"path: /healthz",
			"port: 8081",
			"requests:",
			"limits:",
		},
		"controller-service.yaml": {
			"apiVersion: v1",
			"kind: Service",
			"namespace: adventofcode-agentic",
			"type: ClusterIP",
			"app: controller",
			"name: grpc",
			"port: 50051",
			"name: metrics",
			"port: 8081",
			"name: web",
			"port: 8080",
			"targetPort: web",
		},
		"controller-servicemonitor.yaml": {
			"apiVersion: monitoring.coreos.com/v1",
			"kind: ServiceMonitor",
			"namespace: adventofcode-agentic",
			"release: kube-prometheus-stack",
			"app: controller",
			"port: metrics",
			"path: /metrics",
			"interval: 30s",
		},
		"solver-deployment.yaml": {
			"apiVersion: apps/v1",
			"kind: Deployment",
			"namespace: adventofcode-agentic",
			"replicas: 1",
			"strategy:",
			"type: Recreate",
			"app: solver",
			`image: ghcr.io/brotherlogic/adventofcode-agentic-solver:0.1.0 # {"$imagepolicy": "flux-system:adventofcode-agentic-solver"}`,
			"--controller-addr=controller:50051",
			"--solve-timeout=60s",
			"name: grpc",
			"containerPort: 50052",
			"runAsNonRoot: true",
			"allowPrivilegeEscalation: false",
			"readOnlyRootFilesystem: true",
			"- ALL",
			"requests:",
			"limits:",
		},
		"solver-service.yaml": {
			"apiVersion: v1",
			"kind: Service",
			"namespace: adventofcode-agentic",
			"type: ClusterIP",
			"app: solver",
			"name: grpc",
			"port: 50052",
		},
		"solver-networkpolicy.yaml": {
			"apiVersion: networking.k8s.io/v1",
			"kind: NetworkPolicy",
			"name: solver-isolation",
			"namespace: adventofcode-agentic",
			"app: solver",
			"- Ingress",
			"- Egress",
			"app: controller",
			"port: 50052",
			"port: 50051",
			"kubernetes.io/metadata.name: kube-system",
			"k8s-app: kube-dns",
			"protocol: UDP",
			"protocol: TCP",
			"port: 53",
		},
	}

	rubyPath, rubyErr := exec.LookPath("ruby")

	for file, wants := range manifests {
		t.Run(file, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("failed to read %s: %v", file, err)
			}
			content := string(raw)
			if strings.TrimSpace(content) == "" {
				t.Fatalf("%s is empty", file)
			}
			if strings.Contains(content, "\t") {
				t.Errorf("%s contains invalid tab character in YAML", file)
			}
			assertContainsAll(t, file, content, wants...)

			if file == "solver-service.yaml" {
				if strings.Contains(content, "NodePort") || strings.Contains(content, "LoadBalancer") {
					t.Errorf("%s must be internal-only ClusterIP, found external Service type", file)
				}
			}

			if rubyErr == nil {
				cmd := exec.Command(rubyPath, "-ryaml", "-e", "YAML.load_file(ARGV[0])", file)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Errorf("ruby YAML parse failed for %s: %v\n%s", file, err, string(out))
				}
			}
		})
	}

	if kubectlPath, err := exec.LookPath("kubectl"); err == nil {
		t.Run("kubectl_kustomize", func(t *testing.T) {
			cmd := exec.Command(kubectlPath, "kustomize", ".")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("kubectl kustomize failed: %v\n%s", err, string(out))
			}
		})
	}
}
