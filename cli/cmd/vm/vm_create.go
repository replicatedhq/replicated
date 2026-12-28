package vm

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/internal/poll"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/replicatedhq/replicated/pkg/namesgenerator"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/replicatedhq/replicated/pkg/util"
	"github.com/spf13/cobra"
)

type createOptions struct {
	*Commands
	Name           string
	Distribution   string
	Version        string
	Count          int
	DiskGiB        int64
	TTL            string
	InstanceType   string
	WaitDuration   time.Duration
	Tags           []string
	Network        string
	NetworkPolicy  string
	DryRun         bool
	PublicKeys     []string
	RBACPolicyName string
	OverlayFS      bool
}

func (c *Commands) InitVMCreate(parent *cobra.Command) *cobra.Command {
	r := &createOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create one or more test VMs with specified distribution, version, and configuration options.",
		Long: `Create one or more test VMs with a specified distribution, version, and a variety of customizable configuration options.

This command allows you to provision VMs with different distributions (e.g., Ubuntu, RHEL), versions, instance types, and more. You can set the number of VMs to create, disk size, and specify the network to use. If no network is provided, a new network will be created automatically. You can also assign tags to your VMs and use a TTL (Time-To-Live) to define how long the VMs should live. If no TTL is specified, the default TTL is 1 hour.

By default, the command provisions one VM, but you can customize the number of VMs to create by using the "--count" flag. Additionally, you can use the "--dry-run" flag to simulate the creation without actually provisioning the VMs.

The command also supports a "--wait" flag to wait for the VMs to be ready before returning control, with a customizable timeout duration.`,
		Example: `# Create a single Ubuntu 22.04 VM
replicated vm create --distribution ubuntu --version 22.04

# Create 3 Ubuntu 22.04 VMs
replicated vm create --distribution ubuntu --version 22.04 --count 3

# Create 5 Ubuntu VMs with a custom instance type and disk size
replicated vm create --distribution ubuntu --version 22.04 --count 5 --instance-type r1.medium --disk 100

# Create a VM with an SSH public key
replicated vm create --distribution ubuntu --version 22.04 --ssh-public-key ~/.ssh/id_rsa.pub

# Create a VM with multiple SSH public keys
replicated vm create --distribution ubuntu --version 22.04 --ssh-public-key ~/.ssh/id_rsa.pub --ssh-public-key ~/.ssh/id_ed25519.pub

# Create a VM with an SSH public key, then SSH in.
# The Linux user provisioned on the VM is taken from the part of the key's
# comment before the first '@'. A key with comment "ci@host" creates user "ci",
# so pass --username to vm ssh-endpoint to connect as that user.
ssh-keygen -t ed25519 -C ci@host -f /tmp/ci_key -N ""
replicated vm create --distribution ubuntu --ssh-public-key /tmp/ci_key.pub --name my-vm --wait 5m
ssh -i /tmp/ci_key $(replicated vm ssh-endpoint my-vm --username ci)`,
		SilenceUsage: true,
		RunE:         r.createVM,
		Args:         cobra.NoArgs,
	}
	parent.AddCommand(cmd)
	cmdutil.AllowWide(cmd)
	r.AddQuiet(cmd)

	cmd.Flags().StringVar(&r.Name, "name", "", "VM name (defaults to random name)")
	cmd.Flags().StringVar(&r.Distribution, "distribution", "", "Distribution of the VM to provision")
	cmd.RegisterFlagCompletionFunc("distribution", r.completeVMDistributions)
	cmd.Flags().StringVar(&r.Version, "version", "", "Version to provision (format is distribution dependent)")
	cmd.RegisterFlagCompletionFunc("version", r.completeVMVersions)
	cmd.Flags().IntVar(&r.Count, "count", int(1), "Number of matching VMs to create")
	cmd.Flags().Int64Var(&r.DiskGiB, "disk", int64(50), "Disk Size (GiB) to request per node")
	cmd.Flags().StringVar(&r.TTL, "ttl", "", "VM TTL (duration, max 48h)")
	cmd.Flags().DurationVar(&r.WaitDuration, "wait", time.Second*0, "Wait duration for VM(s) to be ready (leave empty to not wait)")
	cmd.Flags().StringVar(&r.InstanceType, "instance-type", "", "The type of instance to use (e.g. r1.medium)")
	cmd.RegisterFlagCompletionFunc("instance-type", r.completeVMInstanceTypes)
	cmd.Flags().StringVar(&r.Network, "network", "", "The network to use for the VM(s). If not supplied, create a new network")
	cmd.Flags().StringVar(&r.NetworkPolicy, "network-policy", "", "The network policy to use for the VM(s)")

	cmd.Flags().StringArrayVar(&r.Tags, "tag", []string{}, "Tag to apply to the VM (key=value format, can be specified multiple times)")
	cmd.Flags().StringArrayVar(&r.PublicKeys, "ssh-public-key", []string{}, "Path to SSH public key file to add to the VM (can be specified multiple times). The Linux user that receives the key is derived from the key's comment: the portion before the first '@'. For example, a comment of 'runner@host' creates a user named 'runner'; pass that name via 'replicated vm ssh-endpoint --username runner' to connect.")
	cmd.Flags().StringVar(&r.RBACPolicyName, "rbac-policy-name", "", "(alpha) Name of the RBAC policy to assign to the VM (enables automatic vendor-api authentication inside the VM)")
	cmd.Flags().MarkHidden("rbac-policy-name")
	cmd.Flags().BoolVar(&r.OverlayFS, "overlayfs", false, "(alpha) Use overlayfs-backed rootfs management for the VM")
	cmd.Flags().MarkHidden("overlayfs")

	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Dry run")
	cmd.MarkFlagsMutuallyExclusive("quiet", "dry-run")

	_ = cmd.MarkFlagRequired("distribution")

	return cmd
}

func (r *createOptions) createVM(cmd *cobra.Command, args []string) error {
	if r.Name == "" {
		r.Name = namesgenerator.GetRandomName(0)
	}

	tags, err := cmdutil.ParseTags(r.Tags)
	if err != nil {
		return errors.Wrap(err, "parse tags")
	}

	var publicKeys []string
	for _, keyPath := range r.PublicKeys {
		publicKey, err := util.ReadAndValidatePublicKey(keyPath)
		if err != nil {
			return errors.Wrap(err, "validate public key")
		}
		publicKeys = append(publicKeys, publicKey)
	}

	if r.Network != "" && r.NetworkPolicy != "" {
		return errors.New("cannot specify both --network and --network-policy")
	}

	var rbacPolicyID string
	if r.RBACPolicyName != "" {
		p, err := r.API.GetPolicyByName(cmd.Context(), r.RBACPolicyName)
		if err != nil {
			return errors.Wrap(err, "get rbac policy")
		}
		rbacPolicyID = p.ID
	}

	opts := api.CreateVMOpts{
		Name:          r.Name,
		Distribution:  r.Distribution,
		Version:       r.Version,
		Count:         r.Count,
		DiskGiB:       r.DiskGiB,
		Network:       r.Network,
		NetworkPolicy: r.NetworkPolicy,
		TTL:           r.TTL,
		InstanceType:  r.InstanceType,
		Tags:          tags,
		PublicKeys:    publicKeys,
		DryRun:        r.DryRun,
		RBACPolicyID:  rbacPolicyID,
		OverlayFS:     r.OverlayFS,
	}

	vms, err := r.createAndWaitForVM(cmd.Context(), opts)
	var waitTimeout error
	if err != nil {
		var timeout cmdutil.VMTimeoutError
		if errors.As(err, &timeout) {
			// Still print the partially ready VMs below, then exit 124.
			cmdutil.PrintIfError(cmd, err)
			waitTimeout = err
		} else {
			return err
		}
	}

	if r.Quiet {
		for _, vm := range vms {
			if err := r.Identifier(vm.ID); err != nil {
				return err
			}
		}
	} else if opts.DryRun && r.OutputFormat == "json" {
		if err := print.JSON(r.Stdout, map[string]any{"dryRun": true, "result": vms}); err != nil {
			return err
		}
	} else if opts.DryRun {
		// This should not happen, as count should be > 0
		if len(vms) == 0 {
			return errors.New("no vm will be created")
		}
		estimatedCostMessage := fmt.Sprintf("Estimated cost: %s (if run to TTL of %s)", print.CreditsToDollarsDisplay(vms[0].EstimatedCost), vms[0].TTL)
		_, err := fmt.Fprintln(r.Writer, estimatedCostMessage)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(r.Writer, "Dry run succeeded.")
		if err != nil {
			return err
		}
	} else if err := print.VMs(r.OutputFormat, r.Writer, vms, true); err != nil {
		return err
	}

	if waitTimeout != nil {
		// Error details already printed above; map to exit 124 in main only.
		cmd.SilenceErrors = true
		return cmdutil.NewExitError(124, waitTimeout)
	}
	return nil
}

func (r *createOptions) createAndWaitForVM(ctx context.Context, opts api.CreateVMOpts) ([]*types.VM, error) {
	vms, ve, err := r.API.CreateVM(ctx, opts)
	if errors.Is(err, api.ErrForbidden) {
		return nil, cmdutil.MatrixError(err)
	} else if err != nil {
		return nil, errors.Wrap(err, "create vm")
	}

	if ve != nil && ve.Message != "" {
		if ve.ValidationError != nil && len(ve.ValidationError.Errors) > 0 {
			if len(ve.ValidationError.SupportedDistributions) > 0 {
				if err := print.VMVersions("table", r.Writer, ve.ValidationError.SupportedDistributions); err != nil {
					return nil, errors.Wrap(err, "print vm versions")
				}
			}
		}
		return nil, errors.New(ve.Message)
	}

	if opts.DryRun {
		return vms, nil
	}

	// if the wait flag was provided, we poll the api until the vm is ready, or a timeout
	if r.WaitDuration > 0 {
		return waitForVMs(ctx, r.API, vms, r.WaitDuration)
	}

	return vms, nil
}

func waitForVMs(ctx context.Context, client *api.Client, vms []*types.VM, duration time.Duration) ([]*types.VM, error) {
	latest := append([]*types.VM(nil), vms...)
	if len(latest) == 0 {
		return nil, errors.New("no VMs to wait for")
	}
	for _, v := range latest {
		if v == nil {
			return nil, errors.New("missing VM in response")
		}
	}
	err := poll.Until(ctx, duration, 5*time.Second, func(ctx context.Context) (bool, error) {
		ready := true
		for i, vm := range vms {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			v, err := client.GetVM(ctx, vm.ID)
			if err != nil {
				return false, errors.Wrap(err, "get vm")
			}
			if v == nil {
				return false, errors.New("missing VM in response")
			}
			latest[i] = v
			if v.Status == types.VMStatusError {
				return false, errors.New("vm failed to provision")
			}
			if v.Status != types.VMStatusRunning {
				ready = false
			}
		}
		return ready, nil
	})
	if errors.Is(err, poll.ErrTimeout) {
		return latest, cmdutil.VMTimeoutError{VMs: latest, Duration: duration}
	}
	if err != nil {
		return nil, err
	}
	return latest, nil
}
