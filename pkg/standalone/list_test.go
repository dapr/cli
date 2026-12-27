/*
Copyright 2026 The Dapr Authors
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
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListFakeDaprdHelper is not a test. It is the body of the fake daprd
// process that TestListSizeFlags starts.
func TestListFakeDaprdHelper(t *testing.T) {
	if os.Getenv("DAPR_CLI_FAKE_DAPRD") != "1" {
		return
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// startFakeDaprd runs a copy of the test binary named daprd with the given
// daprd arguments, and returns its pid.
func startFakeDaprd(t *testing.T, daprdArgs ...string) int {
	t.Helper()

	self, err := os.Executable()
	require.NoError(t, err)
	content, err := os.ReadFile(self)
	require.NoError(t, err)
	daprdPath := filepath.Join(t.TempDir(), "daprd")
	require.NoError(t, os.WriteFile(daprdPath, content, 0o755))

	args := append([]string{"-test.run=TestListFakeDaprdHelper", "--"}, daprdArgs...)
	cmd := exec.Command(daprdPath, args...)
	cmd.Env = append(os.Environ(), "DAPR_CLI_FAKE_DAPRD=1")
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return cmd.Process.Pid
}

func findListed(t *testing.T, pid int) ListOutput {
	t.Helper()
	var last []ListOutput
	for range 50 {
		apps, err := List()
		require.NoError(t, err)
		last = apps
		for _, app := range apps {
			if app.DaprdPID == pid {
				return app
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("daprd pid %d not listed, got %v", pid, last)
	return ListOutput{}
}

func TestListSizeFlags(t *testing.T) {
	// "dapr run" starts daprd with the size flags as quantities, for example "--max-body-size 10Mi".
	pid := startFakeDaprd(t, "--app-id", "sizeapp", "--max-body-size", "10Mi", "--read-buffer-size", "8Ki")
	app := findListed(t, pid)
	assert.Equal(t, 10<<20, app.MaxRequestBodySize)
	assert.Equal(t, 8<<10, app.HTTPReadBufferSize)
}
