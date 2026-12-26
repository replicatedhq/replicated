package vm

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

type portExposeOptions struct {
	*Commands
	Port      int
	Protocols []string
}

func (c *Commands) InitVMPortExpose(parent *cobra.Command) *cobra.Command {
	r := &portExposeOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "expose VM_ID_OR_NAME --port PORT",
		Short: "Expose a port on a vm to the public internet.",
		Long: `The 'vm port expose' command is used to expose a specified port on a vm to the public internet. When exposing a port, the command automatically creates a DNS entry and, if using the "https" protocol, provisions a TLS certificate for secure communication.

This command supports different protocols including "http", "https", "ws", and "wss" for web traffic and web socket communication.`,
		Example: `# Expose port for Embedded Cluster (Port: 30000) with HTTP Protocol
replicated vm port expose VM_ID_OR_NAME --port 30000 --protocol http

# Expose port 8080 with HTTPS protocol
replicated vm port expose VM_ID_OR_NAME --port 8080 --protocol https

# Expose port 8080 with multiple protocols
replicated vm port expose VM_ID_OR_NAME --port 8080 --protocol http,https

# Expose port 8080 and display the result in JSON format
replicated vm port expose VM_ID_OR_NAME --port 8080 --protocol https --output json`,
		RunE:              r.vmPortExpose,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: r.completeVMIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().IntVar(&r.Port, "port", 0, "Port to expose (required)")
	err := cmd.MarkFlagRequired("port")
	if err != nil {
		panic(err)
	}
	cmd.Flags().StringSliceVar(&r.Protocols, "protocol", []string{"http", "https"}, `Protocol to expose (valid values are "http", "https", "ws" and "wss")`)

	return cmd
}

func (r *portExposeOptions) vmPortExpose(cmd *cobra.Command, args []string) error {
	vmID, err := r.getVMIDFromArg(cmd.Context(), args[0])
	if err != nil {
		return err
	}

	if len(r.Protocols) == 0 {
		return errors.New("at least one protocol must be specified")
	}

	port, err := r.API.ExposeVMPort(cmd.Context(), vmID,
		r.Port, r.Protocols,
	)
	if err != nil {
		return err
	}

	return print.VMPort(r.OutputFormat, r.Stdout, port)
}
