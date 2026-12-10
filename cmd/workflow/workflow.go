/*
Copyright 2025 The Dapr Authors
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
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/dapr/cli/pkg/kubernetes"
	"github.com/dapr/cli/pkg/standalone"
	"github.com/dapr/cli/pkg/workflow"
	"github.com/dapr/kit/ptr"
	kittime "github.com/dapr/kit/time"
)

const (
	outputFormatShort = "short"
	outputFormatWide  = "wide"
	outputFormatYAML  = "yaml"
	outputFormatJSON  = "json"
	outputFormatIDs   = "ids"
)

var (
	flagKubernetesMode bool
	flagDaprNamespace  string
	flagAppID          string
)

var WorkflowCmd = &cobra.Command{
	Use:     "workflow",
	Short:   "Workflow management commands. Use -k to target a Kubernetes Dapr cluster.",
	Aliases: []string{"wf"},
}

func init() {
	WorkflowCmd.PersistentFlags().BoolVarP(&flagKubernetesMode, "kubernetes", "k", false, "Target a Kubernetes dapr installation")
	WorkflowCmd.PersistentFlags().StringVarP(&flagDaprNamespace, "namespace", "n", "default", "Namespace to perform workflow operation on")
	WorkflowCmd.PersistentFlags().StringVarP(&flagAppID, "app-id", "a", "", "The app ID owner of the workflow instance")
}

// OutputFunc adds the --output flag to cmd, with the formats every workflow
// command prints and any extra ones.
func OutputFunc(cmd *cobra.Command, extra ...string) *string {
	outputs := append([]string{
		outputFormatShort,
		outputFormatWide,
		outputFormatYAML,
		outputFormatJSON,
	}, extra...)

	var outputFormat string
	cmd.Flags().StringVarP(&outputFormat, "output", "o", outputFormatShort, fmt.Sprintf("Output format. One of %s",
		strings.Join(outputs, ", ")),
	)

	pre := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if !slices.Contains(outputs, outputFormat) {
			return fmt.Errorf("invalid value for --output. Supported values are %s", strings.Join(outputs, ", "))
		}

		if pre != nil {
			return pre(cmd, args)
		}
		return nil
	}

	return &outputFormat
}

// Target is the Dapr installation and app ID the --kubernetes, --namespace
// and --app-id flags of a workflow command point at.
func Target(cmd *cobra.Command) (kubernetes bool, namespace, appID string, err error) {
	appID, err = getWorkflowAppID(cmd)
	return flagKubernetesMode, flagDaprNamespace, appID, err
}

func getWorkflowAppID(cmd *cobra.Command) (string, error) {
	if cmd.Flags().Changed("app-id") {
		return flagAppID, nil
	}

	var errRequired = fmt.Errorf("the app ID is required when there are multiple Dapr instances. Please specify it using the --app-id flag")
	var errNotFound = fmt.Errorf("no Dapr instances found. Please ensure that Dapr is running")

	if flagKubernetesMode {
		list, err := kubernetes.List(flagDaprNamespace)
		if err != nil {
			return "", err
		}

		if len(list) == 0 {
			return "", errNotFound
		}

		if len(list) != 1 {
			return "", errRequired
		}

		return list[0].AppID, nil
	}

	list, err := standalone.List()
	if err != nil {
		return "", err
	}

	if len(list) == 0 {
		return "", errNotFound
	}

	if len(list) != 1 {
		return "", errRequired
	}

	return list[0].AppID, nil
}

// ParseDurationTimestamp parses a timestamp, or a duration from now, into the
// past when durationPast is set.
func ParseDurationTimestamp(str string, durationPast bool) (*time.Time, error) {
	dur, err := time.ParseDuration(str)
	if err == nil {
		if durationPast {
			dur = -dur
		}
		return ptr.Of(time.Now().Add(dur)), nil
	}

	ts, err := kittime.ParseTime(str, nil)
	if err != nil {
		return nil, err
	}

	return ptr.Of(ts), nil
}

func filterCmd(cmd *cobra.Command) *workflow.Filter {
	filter := new(workflow.Filter)

	var (
		name   string
		status string
		maxAge string

		listStatuses = workflow.RuntimeStatuses
	)

	cmd.Flags().StringVarP(&name, "filter-name", "w", "", "Filter only the workflows with the given name")
	cmd.Flags().StringVarP(&status, "filter-status", "s", "", "Filter only the workflows with the given runtime status. One of "+strings.Join(listStatuses, ", "))
	cmd.Flags().StringVarP(&maxAge, "filter-max-age", "m", "", "Filter only the workflows started within the given duration or timestamp. Examples: 300ms, 1.5h or 2h45m, 2023-01-02T15:04:05 or 2023-01-02")

	pre := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("filter-name") {
			filter.Name = &name
		}
		if cmd.Flags().Changed("filter-status") {
			if !slices.Contains(listStatuses, status) {
				return errors.New("invalid value for --filter-status. Supported values are " + strings.Join(listStatuses, ", "))
			}
			filter.Status = &status
		}

		if cmd.Flags().Changed("filter-max-age") {
			var err error
			filter.MaxAge, err = ParseDurationTimestamp(maxAge, true)
			if err != nil {
				return err
			}
		}

		if pre != nil {
			return pre(cmd, args)
		}

		return nil
	}

	return filter
}

type connFlag struct {
	connectionString *string
	tableName        *string
}

func connectionCmd(cmd *cobra.Command) *connFlag {
	var (
		flagConnectionString string
		flagTableName        string
	)

	cmd.Flags().StringVarP(&flagConnectionString, "connection-string", "c", "", "Only used for Dapr runtime versions 1.16. The connection string used to connect and authenticate to the actor state store")
	cmd.Flags().StringVarP(&flagTableName, "table-name", "t", "", "The name of the table or collection which is used as the actor state store")

	var cflag connFlag
	pre := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("connection-string") {
			cflag.connectionString = &flagConnectionString
		}

		if cmd.Flags().Changed("table-name") {
			cflag.tableName = &flagTableName
		}

		if pre != nil {
			return pre(cmd, args)
		}

		return nil
	}

	return &cflag
}

type instanceIDFlag struct {
	instanceID *string
}

func instanceIDCmd(cmd *cobra.Command) *instanceIDFlag {
	var instanceID string
	iFlag := new(instanceIDFlag)

	cmd.Flags().StringVarP(&instanceID, "instance-id", "i", "", "The target workflow instance ID.")

	pre := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("instance-id") {
			iFlag.instanceID = &instanceID
		}

		if pre != nil {
			return pre(cmd, args)
		}

		return nil
	}

	return iFlag
}

type inputFlag struct {
	input *string
}

func inputCmd(cmd *cobra.Command) *inputFlag {
	var input string
	iFlag := new(inputFlag)

	cmd.Flags().StringVarP(&input, "input", "x", "", "Optional input data for the new workflow instance. Valid JSON is passed as is, anything else as a JSON string; to pass JSON text such as 123 or true as a string, quote it: '\"123\"'.")

	pre := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("input") {
			iFlag.input = &input
		}

		if pre != nil {
			return pre(cmd, args)
		}

		return nil
	}

	return iFlag
}
