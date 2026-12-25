/*
Copyright 2021 The Dapr Authors
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package standalone

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	"github.com/dapr/cli/utils"
	"github.com/dapr/kit/ptr"
)

func TestStandaloneConfig(t *testing.T) {
	testFile := "./test.yaml"

	t.Run("Standalone config", func(t *testing.T) {
		expectConfigZipkin := `apiVersion: dapr.io/v1alpha1
kind: Configuration
metadata:
  name: daprConfig
spec:
  tracing:
    samplingRate: "1"
    zipkin:
      endpointAddress: http://test_zipkin_host:9411/api/v2/spans
`
		os.Remove(testFile)
		createDefaultConfiguration("test_zipkin_host", testFile)
		assert.FileExists(t, testFile)
		content, err := os.ReadFile(testFile)
		assert.NoError(t, err)
		assert.Equal(t, expectConfigZipkin, string(content))
	})

	t.Run("Standalone config slim", func(t *testing.T) {
		expectConfigSlim := `apiVersion: dapr.io/v1alpha1
kind: Configuration
metadata:
  name: daprConfig
spec: {}
`
		os.Remove(testFile)
		createDefaultConfiguration("", testFile)
		assert.FileExists(t, testFile)
		content, err := os.ReadFile(testFile)
		assert.NoError(t, err)
		assert.Equal(t, expectConfigSlim, string(content))
	})

	os.Remove(testFile)
}

func TestResolveImageWithGHCR(t *testing.T) {
	expectedRedisImageName := "ghcr.io/dapr/3rdparty/redis:6"
	expectedZipkinImageName := "ghcr.io/dapr/3rdparty/zipkin"
	expectedPlacementImageName := "ghcr.io/dapr/dapr"

	redisImageInfo := daprImageInfo{
		ghcrImageName:      redisGhcrImageName,
		dockerHubImageName: redisDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "ghcr",
	}
	zipkinImageInfo := daprImageInfo{
		ghcrImageName:      zipkinGhcrImageName,
		dockerHubImageName: zipkinDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "ghcr",
	}
	placementImageInfo := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "ghcr",
	}

	tests := []struct {
		name      string
		args      daprImageInfo
		expect    string
		expectErr bool
	}{
		{"Test Redis image name", redisImageInfo, expectedRedisImageName, false},
		{"Test Zipkin image name", zipkinImageInfo, expectedZipkinImageName, false},
		{"Test Dapr image name", placementImageInfo, expectedPlacementImageName, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := resolveImageURI(test.args)
			assert.Equal(t, test.expectErr, err != nil)
			assert.Equal(t, test.expect, got)
		})
	}
}

func TestResolveImageWithDockerHub(t *testing.T) {
	expectedRedisImageName := "docker.io/redis:6"
	expectedZipkinImageName := "docker.io/openzipkin/zipkin"
	expectedPlacementImageName := "docker.io/daprio/dapr"

	redisImageInfo := daprImageInfo{
		ghcrImageName:      redisGhcrImageName,
		dockerHubImageName: redisDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "dockerhub",
	}
	zipkinImageInfo := daprImageInfo{
		ghcrImageName:      zipkinGhcrImageName,
		dockerHubImageName: zipkinDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "dockerhub",
	}
	placementImageInfo := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "dockerhub",
	}

	tests := []struct {
		name      string
		args      daprImageInfo
		expect    string
		expectErr bool
	}{
		{"Test Redis image name", redisImageInfo, expectedRedisImageName, false},
		{"Test Zipkin image name", zipkinImageInfo, expectedZipkinImageName, false},
		{"Test Dapr image name", placementImageInfo, expectedPlacementImageName, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := resolveImageURI(test.args)
			assert.Equal(t, test.expectErr, err != nil)
			assert.Equal(t, test.expect, got)
		})
	}
}

func TestResolveImageWithPrivateRegistry(t *testing.T) {
	expectedRedisImageName := "docker.io/username/dapr/3rdparty/redis:6"
	expectedZipkinImageName := "docker.io/username/dapr/3rdparty/zipkin"
	expectedPlacementImageName := "docker.io/username/dapr/dapr"

	redisImageInfo := daprImageInfo{
		ghcrImageName:      redisGhcrImageName,
		dockerHubImageName: redisDockerImageName,
		imageRegistryURL:   "docker.io/username",
		imageRegistryName:  "",
	}
	zipkinImageInfo := daprImageInfo{
		ghcrImageName:      zipkinGhcrImageName,
		dockerHubImageName: zipkinDockerImageName,
		imageRegistryURL:   "docker.io/username",
		imageRegistryName:  "",
	}
	placementImageInfo := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "docker.io/username",
		imageRegistryName:  "",
	}

	tests := []struct {
		name      string
		args      daprImageInfo
		expect    string
		expectErr bool
	}{
		{"Test Redis image name", redisImageInfo, expectedRedisImageName, false},
		{"Test Zipkin image name", zipkinImageInfo, expectedZipkinImageName, false},
		{"Test Dapr image name", placementImageInfo, expectedPlacementImageName, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := resolveImageURI(test.args)
			assert.Equal(t, test.expectErr, err != nil)
			assert.Equal(t, test.expect, got)
		})
	}
}

func TestRedisImageInfo(t *testing.T) {
	tests := []struct {
		name              string
		redisStack        bool
		imageRegistryURL  string
		imageRegistryName string
		expect            string
	}{
		{
			name:              "standard redis with Docker Hub",
			redisStack:        false,
			imageRegistryName: dockerContainerRegistryName,
			expect:            "docker.io/redis:6",
		},
		{
			name:              "redis stack with Docker Hub",
			redisStack:        true,
			imageRegistryName: dockerContainerRegistryName,
			expect:            "docker.io/redis/redis-stack-server:7.2.0-v19",
		},
		{
			name:              "standard redis with GHCR",
			redisStack:        false,
			imageRegistryName: githubContainerRegistryName,
			expect:            "ghcr.io/dapr/3rdparty/redis:6",
		},
		{
			name:              "redis stack with GHCR",
			redisStack:        true,
			imageRegistryName: githubContainerRegistryName,
			expect:            "ghcr.io/dapr/3rdparty/redis-stack-server:7.2.0-v19",
		},
		{
			name:             "redis stack with private registry",
			redisStack:       true,
			imageRegistryURL: "docker.io/username",
			expect:           "docker.io/username/dapr/3rdparty/redis-stack-server:7.2.0-v19",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveImageURI(redisImageInfo(test.redisStack, test.imageRegistryURL, test.imageRegistryName))
			assert.NoError(t, err)
			assert.Equal(t, test.expect, got)
		})
	}
}

func TestResolveImageErr(t *testing.T) {
	redisImageInfo := daprImageInfo{
		ghcrImageName:      redisGhcrImageName,
		dockerHubImageName: redisDockerImageName,
		imageRegistryURL:   "docker.io",
		imageRegistryName:  "",
	}
	zipkinImageInfo := daprImageInfo{
		ghcrImageName:      zipkinGhcrImageName,
		dockerHubImageName: zipkinDockerImageName,
		imageRegistryURL:   ghcrURI,
		imageRegistryName:  "",
	}
	placementImageInfo := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "value_other_than_dockerhub_or_ghcr",
	}

	tests := []struct {
		name      string
		args      daprImageInfo
		expect    string
		expectErr bool
	}{
		{"Test Redis image name", redisImageInfo, "", true},
		{"Test Zipkin image name", zipkinImageInfo, "", true},
		{"Test Dapr image name", placementImageInfo, "", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveImageURI(test.args)
			assert.Equal(t, test.expectErr, err != nil)
			assert.Equal(t, test.expect, got)
		})
	}
}

func TestCheckFallbackImg(t *testing.T) {
	daprImgWithPrivateRegAndDefAsDocker := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "example.io/user",
		imageRegistryName:  "dockerhub",
	}
	daprImgWithPrivateRegAndDefAsGHCR := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "example.io/user",
		imageRegistryName:  "ghcr",
	}
	daprImgWithPrivateRegAndNoDef := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "example.io/user",
		imageRegistryName:  "",
	}
	daprImgWithDefAsDocker := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "dockerhub",
	}
	daprImgWithDefAsGHCR := daprImageInfo{
		ghcrImageName:      daprGhcrImageName,
		dockerHubImageName: daprDockerImageName,
		imageRegistryURL:   "",
		imageRegistryName:  "ghcr",
	}

	tests := []struct {
		name      string
		imageInfo daprImageInfo
		fromDir   string
		expect    bool
	}{
		{"checkFallbackImg() with private registry and def as Docker Hub", daprImgWithPrivateRegAndDefAsDocker, "", false},
		{"checkFallbackImg() with private registry and def as GHCR", daprImgWithPrivateRegAndDefAsGHCR, "", false},
		{"checkFallbackImg() with private registry with no Def", daprImgWithPrivateRegAndNoDef, "", false},
		{"checkFallbackImg() with no private registry and def as Docker Hub", daprImgWithDefAsDocker, "", false},
		{"checkFallbackImg() with no private registry and def as GHCR", daprImgWithDefAsGHCR, "", true},
		{"checkFallbackImg() airgap mode with no private registry and def as GHCR", daprImgWithDefAsGHCR, "testDir", false},
		{"checkFallbackImg() airgap mode with no private registry and def as Docker Hub", daprImgWithDefAsDocker, "testDir", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := useGHCR(test.imageInfo, test.fromDir)
			assert.Equal(t, test.expect, got)
		})
	}
}

func TestIsAirGapInit(t *testing.T) {
	tests := []struct {
		name    string
		fromDir string
		expect  bool
	}{
		{"empty string", "", false},
		{"string with spaces", "   ", false},
		{"string with value", "./local-dir", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setAirGapInit(test.fromDir)
			assert.Equal(t, test.expect, isAirGapInit)
		})
	}
}

func TestInitLogActualContainerRuntimeName(t *testing.T) {
	tests := []struct {
		containerRuntime string
		testName         string
	}{
		{"podman", "Init should log podman as container runtime"},
		{"docker", "Init should log docker as container runtime"},
	}
	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			containerRuntimeAvailable := utils.IsContainerRuntimeInstalled(test.containerRuntime)
			if containerRuntimeAvailable {
				t.Skip("Skipping test as container runtime is available")
			}

			err := Init(InitOptions{
				RuntimeVersion:                     latestVersion,
				ContainerRuntime:                   test.containerRuntime,
				SchedulerOverrideBroadcastHostPort: ptr.Of("localhost:50006"),
			})
			assert.Error(t, err)
			assert.Contains(t, err.Error(), test.containerRuntime)
			assert.Contains(t, err.Error(), "dapr init --slim")
		})
	}
}

func TestContainerRuntimeNotAvailableError(t *testing.T) {
	for _, containerRuntime := range []string{"docker", "podman"} {
		t.Run(containerRuntime, func(t *testing.T) {
			msg := containerRuntimeNotAvailableError(containerRuntime).Error()

			// The first sentence does not change, so that scripts that match it still work.
			assert.True(t, strings.HasPrefix(msg, "could not connect to "+containerRuntime+". "+containerRuntime+" may not be installed or running."), msg)
			assert.Contains(t, msg, "To install Dapr without "+containerRuntime+", run: dapr init --slim")
			assert.Contains(t, msg, noContainerRuntimeDocsURL)
		})
	}
}

func TestInitWithoutContainerRuntime(t *testing.T) {
	origIsContainerRuntimeInstalled := isContainerRuntimeInstalled
	t.Cleanup(func() { isContainerRuntimeInstalled = origIsContainerRuntimeInstalled })

	for _, containerRuntime := range []string{"docker", "podman"} {
		t.Run(containerRuntime, func(t *testing.T) {
			var checked []string
			isContainerRuntimeInstalled = func(name string) bool {
				checked = append(checked, name)
				return false
			}
			installPath := t.TempDir()

			err := Init(InitOptions{
				RuntimeVersion:                     latestVersion,
				ContainerRuntime:                   containerRuntime,
				DaprInstallPath:                    installPath,
				SchedulerOverrideBroadcastHostPort: ptr.Of("localhost:50006"),
			})

			require.Error(t, err)
			assert.Equal(t, containerRuntimeNotAvailableError(containerRuntime).Error(), err.Error())
			assert.Contains(t, err.Error(), "dapr init --slim")
			assert.Equal(t, []string{containerRuntime}, checked)

			// Init stops before it writes a file.
			entries, err := os.ReadDir(installPath)
			require.NoError(t, err)
			assert.Empty(t, entries)
		})
	}
}

func TestIsSchedulerPlacementIncluded(t *testing.T) {
	scenarios := []struct {
		version    string
		isIncluded bool
	}{
		{"1.15.0", false},
		{"1.17.0", false},
		{"1.18.1", false},
		{"1.19.0-rc.1", true},
		{"1.19.0", true},
		{"1.20.0", true},
		{"edge", true},
		{"dev", true},
	}
	for _, scenario := range scenarios {
		t.Run("isSchedulerPlacementIncludedIn"+scenario.version, func(t *testing.T) {
			included, err := isSchedulerPlacementIncluded(scenario.version)
			assert.NoError(t, err)
			assert.Equal(t, scenario.isIncluded, included)
		})
	}
}

func TestIsSchedulerIncluded(t *testing.T) {
	scenarios := []struct {
		version    string
		isIncluded bool
	}{
		{"1.13.0-rc.1", false},
		{"1.13.0", false},
		{"1.13.1", false},
		{"1.14.0", true},
		{"1.14.0-rc.1", true},
		{"1.14.0-mycompany.1", true},
		{"1.14.1", true},
		{"edge", true},
		{"dev", true},
	}
	for _, scenario := range scenarios {
		t.Run("isSchedulerIncludedIn"+scenario.version, func(t *testing.T) {
			included, err := isSchedulerIncluded(scenario.version)
			assert.NoError(t, err)
			assert.Equal(t, scenario.isIncluded, included)
		})
	}
}

func TestPublishPortNetworkArgs(t *testing.T) {
	assert.Equal(t, []string{"--network", "private"}, publishPortNetworkArgs("podman"))
	assert.Nil(t, publishPortNetworkArgs("docker"))
}

func TestCreateSlimStateStore(t *testing.T) {
	t.Run("writes a sqlite actor state store into an empty components folder", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))

		store, err := createSlimStateStore(installDir, "1.19.0")
		require.NoError(t, err)
		assert.Empty(t, store.skipReason)
		assert.Equal(t, filepath.Join(installDir, "components", "statestore.yaml"), store.path)
		assert.DirExists(t, filepath.Join(installDir, "state"))

		content, err := os.ReadFile(store.path)
		require.NoError(t, err)
		var actual map[string]interface{}
		require.NoError(t, yaml.Unmarshal(content, &actual))
		assert.Equal(t, map[string]interface{}{
			"apiVersion": "dapr.io/v1alpha1",
			"kind":       "Component",
			"metadata":   map[interface{}]interface{}{"name": "statestore"},
			"spec": map[interface{}]interface{}{
				"type":    "state.sqlite",
				"version": "v1",
				"metadata": []interface{}{
					map[interface{}]interface{}{"name": "connectionString", "value": "file:" + filepath.Join(installDir, "state", "statestore.db")},
					map[interface{}]interface{}{"name": "actorStateStore", "value": "true"},
				},
			},
		}, actual)
	})

	t.Run("writes an absolute database path for a relative install folder", func(t *testing.T) {
		// dapr init --slim --runtime-path ./runtime gives a relative install folder.
		t.Chdir(t.TempDir())
		wd, err := os.Getwd()
		require.NoError(t, err)
		installDir := filepath.Join("runtime", ".dapr")
		require.NoError(t, makeDefaultComponentsDir(installDir))

		store, err := createSlimStateStore(installDir, "1.19.0")
		require.NoError(t, err)

		content, err := os.ReadFile(store.path)
		require.NoError(t, err)
		var actual component
		require.NoError(t, yaml.Unmarshal(content, &actual))
		require.NotEmpty(t, actual.Spec.Metadata)
		assert.Equal(t, componentMetadataItem{
			Name:  "connectionString",
			Value: "file:" + filepath.Join(wd, "runtime", ".dapr", "state", "statestore.db"),
		}, actual.Spec.Metadata[0])

		// A later Docker init in the same folder still finds the file as its own.
		removed, err := removeSlimStateStore(installDir)
		require.NoError(t, err)
		assert.True(t, removed)
	})

	t.Run("keeps a components folder that already has components and says why", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))
		existing := filepath.Join(installDir, "components", "redis.yml")
		require.NoError(t, os.WriteFile(existing, []byte("kind: Component\n"), 0o600))

		store, err := createSlimStateStore(installDir, "1.19.0")
		require.NoError(t, err)
		assert.Empty(t, store.path)
		assert.Contains(t, store.skipReason, filepath.Join(installDir, "components")+" already has component files")
		assert.Contains(t, store.skipReason, "actorStateStore")
		assert.NoFileExists(t, filepath.Join(installDir, "components", "statestore.yaml"))
		assert.NoDirExists(t, filepath.Join(installDir, "state"))
	})

	t.Run("writes nothing for a runtime without the sqlite state store", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))

		store, err := createSlimStateStore(installDir, "1.9.6")
		require.NoError(t, err)
		assert.Empty(t, store.path)
		assert.Contains(t, store.skipReason, "Dapr 1.9.6 has no SQLite state store")
		assert.NoFileExists(t, filepath.Join(installDir, "components", "statestore.yaml"))
	})

	t.Run("errors when the components folder is missing", func(t *testing.T) {
		_, err := createSlimStateStore(t.TempDir(), "1.19.0")
		require.Error(t, err)
	})
}

func TestHasSQLiteStateStore(t *testing.T) {
	for version, want := range map[string]bool{
		"1.9.6":       false,
		"1.10.0-rc.1": true,
		"1.10.0":      true,
		"1.19.0":      true,
		"edge":        true,
		"dev":         true,
	} {
		assert.Equal(t, want, hasSQLiteStateStore(version), version)
	}
}

func TestSQLiteConnectionString(t *testing.T) {
	assert.Equal(t, "file:/home/user/.dapr/state/statestore.db", sqliteConnectionString("/home/user/.dapr/state/statestore.db"))
	// The SQLite state store splits the options at "?". SQLite ends the path at "#" and decodes "%XX".
	assert.Equal(t, "file:/home/a%3Fb%23c%2541/.dapr/state/statestore.db", sqliteConnectionString("/home/a?b#c%41/.dapr/state/statestore.db"))
}

func TestRemoveSlimStateStore(t *testing.T) {
	t.Run("removes the state store that slim init wrote", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))
		store, err := createSlimStateStore(installDir, "1.19.0")
		require.NoError(t, err)
		require.FileExists(t, store.path)

		removed, err := removeSlimStateStore(installDir)
		require.NoError(t, err)
		assert.True(t, removed)
		assert.NoFileExists(t, store.path)

		// The Docker init then writes the Redis state store.
		require.NoError(t, createRedisStateStore(daprDefaultHost, filepath.Join(installDir, "components")))
		content, err := os.ReadFile(store.path)
		require.NoError(t, err)
		assert.Contains(t, string(content), "state.redis")
	})

	t.Run("keeps a state store that the user changed", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))
		store, err := createSlimStateStore(installDir, "1.19.0")
		require.NoError(t, err)
		content, err := os.ReadFile(store.path)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(store.path, append(content, []byte("# my change\n")...), 0o600))

		removed, err := removeSlimStateStore(installDir)
		require.NoError(t, err)
		assert.False(t, removed)
		assert.FileExists(t, store.path)
	})

	t.Run("keeps the redis state store", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))
		componentsDir := filepath.Join(installDir, "components")
		require.NoError(t, createRedisStateStore(daprDefaultHost, componentsDir))

		removed, err := removeSlimStateStore(installDir)
		require.NoError(t, err)
		assert.False(t, removed)
		assert.FileExists(t, filepath.Join(componentsDir, "statestore.yaml"))
	})

	t.Run("does nothing without a state store", func(t *testing.T) {
		installDir := t.TempDir()
		require.NoError(t, makeDefaultComponentsDir(installDir))

		removed, err := removeSlimStateStore(installDir)
		require.NoError(t, err)
		assert.False(t, removed)
	})
}

func TestInitSuccessMessage(t *testing.T) {
	t.Run("docker install runs the services", func(t *testing.T) {
		assert.Equal(t, "Success! Dapr is up and running. To get started, go here: https://docs.dapr.io/getting-started",
			InitSuccessMessage(false, false))
		assert.Equal(t, InitSuccessMessage(false, false), InitSuccessMessage(false, true))
	})

	t.Run("slim install runs nothing yet", func(t *testing.T) {
		msg := InitSuccessMessage(true, false)
		assert.NotContains(t, msg, "up and running")
		assert.Contains(t, msg, "Success! Dapr is installed in slim mode.")
		assert.Contains(t, msg, "starts the placement and scheduler services when they are not running.")
	})

	t.Run("slim install with scheduler placement", func(t *testing.T) {
		msg := InitSuccessMessage(true, true)
		assert.Contains(t, msg, "Success! Dapr is installed in slim mode.")
		assert.Contains(t, msg, "starts the scheduler service when it is not running.")
		assert.NotContains(t, msg, "placement and scheduler")
	})
}

func TestInstallArchiveIgnoresRemovalFailure(t *testing.T) {
	if runtime.GOOS == daprWindowsOS || os.Geteuid() == 0 {
		t.Skip("needs a directory whose files cannot be removed")
	}

	archiveDir, binDir := t.TempDir(), t.TempDir()
	archive := filepath.Join(archiveDir, "daprd.tar.gz")
	f, err := os.Create(archive)
	require.NoError(t, err)
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "daprd", Mode: 0o600, Size: 5}))
	_, err = tw.Write([]byte("daprd"))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	require.NoError(t, f.Close())

	require.NoError(t, os.Chmod(archiveDir, 0o500))
	t.Cleanup(func() { os.Chmod(archiveDir, 0o700) })

	require.NoError(t, installArchive(archive, binDir, "daprd"))
	assert.FileExists(t, archive)
	info, err := os.Stat(filepath.Join(binDir, "daprd"))
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&0o100, "daprd should be executable")
}
