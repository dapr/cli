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

package workflow

import (
	"testing"

	"github.com/dapr/durabletask-go/api/protos"
	"github.com/dapr/kit/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var inputCases = []struct {
	name  string
	input string
	want  string
}{
	{name: "number", input: `500`, want: `500`},
	{name: "float", input: `1.5`, want: `1.5`},
	{name: "boolean", input: `true`, want: `true`},
	{name: "null", input: `null`, want: `null`},
	{name: "json string", input: `"yes"`, want: `"yes"`},
	{name: "object", input: `{"a":1,"b":[1,2]}`, want: `{"a":1,"b":[1,2]}`},
	{name: "array", input: `[1,"two"]`, want: `[1,"two"]`},
	{name: "plain text", input: `yes`, want: `"yes"`},
	{name: "text with quotes", input: `say "hi"`, want: `"say \"hi\""`},
	{name: "invalid json", input: `{"a":`, want: `"{\"a\":"`},
	{name: "empty", input: ``, want: `""`},
}

func TestRunOptionsInput(t *testing.T) {
	for _, tc := range inputCases {
		t.Run(tc.name, func(t *testing.T) {
			var req protos.CreateInstanceRequest
			for _, o := range runOptions(RunOptions{Input: ptr.Of(tc.input)}) {
				require.NoError(t, o(&req))
			}
			require.NotNil(t, req.GetInput())
			assert.Equal(t, tc.want, req.GetInput().GetValue())
		})
	}

	t.Run("no input", func(t *testing.T) {
		var req protos.CreateInstanceRequest
		for _, o := range runOptions(RunOptions{}) {
			require.NoError(t, o(&req))
		}
		assert.Nil(t, req.GetInput())
	})
}

func TestRaiseEventOptionsInput(t *testing.T) {
	for _, tc := range inputCases {
		t.Run(tc.name, func(t *testing.T) {
			var req protos.RaiseEventRequest
			for _, o := range raiseEventOptions(RaiseEventOptions{Input: ptr.Of(tc.input)}) {
				require.NoError(t, o(&req))
			}
			require.NotNil(t, req.GetInput())
			assert.Equal(t, tc.want, req.GetInput().GetValue())
		})
	}

	t.Run("no input", func(t *testing.T) {
		var req protos.RaiseEventRequest
		for _, o := range raiseEventOptions(RaiseEventOptions{}) {
			require.NoError(t, o(&req))
		}
		assert.Nil(t, req.GetInput())
	})
}

func TestTerminateOptionsOutput(t *testing.T) {
	for _, tc := range inputCases {
		t.Run(tc.name, func(t *testing.T) {
			var req protos.TerminateRequest
			for _, o := range terminateOptions(TerminateOptions{Output: ptr.Of(tc.input)}) {
				require.NoError(t, o(&req))
			}
			require.NotNil(t, req.GetOutput())
			assert.Equal(t, tc.want, req.GetOutput().GetValue())
		})
	}

	t.Run("no output", func(t *testing.T) {
		var req protos.TerminateRequest
		for _, o := range terminateOptions(TerminateOptions{}) {
			require.NoError(t, o(&req))
		}
		assert.Nil(t, req.GetOutput())
	})
}

func TestRerunOptionsInput(t *testing.T) {
	for _, tc := range inputCases {
		t.Run(tc.name, func(t *testing.T) {
			var req protos.RerunWorkflowFromEventRequest
			for _, o := range rerunOptions(ReRunOptions{Input: ptr.Of(tc.input)}) {
				require.NoError(t, o(&req))
			}
			assert.True(t, req.GetOverwriteInput())
			require.NotNil(t, req.GetInput())
			assert.Equal(t, tc.want, req.GetInput().GetValue())
		})
	}

	t.Run("no input", func(t *testing.T) {
		var req protos.RerunWorkflowFromEventRequest
		for _, o := range rerunOptions(ReRunOptions{NewInstanceID: ptr.Of("new")}) {
			require.NoError(t, o(&req))
		}
		assert.False(t, req.GetOverwriteInput())
		assert.Nil(t, req.GetInput())
		assert.Equal(t, "new", req.GetNewInstanceID())
	})
}
