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
	"encoding/json"

	"google.golang.org/protobuf/types/known/wrapperspb"
)

// rawJSON returns the payload to send for a user-supplied input or output
// flag. Valid JSON is sent as typed, so `500` arrives as a number and
// `{"a":1}` as an object. Anything else is sent as a JSON string, so plain
// text such as `yes` keeps arriving as the string "yes".
func rawJSON(s string) *wrapperspb.StringValue {
	if json.Valid([]byte(s)) {
		return wrapperspb.String(s)
	}

	b, _ := json.Marshal(s)
	return wrapperspb.String(string(b))
}
