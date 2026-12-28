package release

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	kotsrelease "github.com/replicatedhq/replicated/pkg/kots/release"
	"github.com/spf13/cobra"
)

type downloadOptions struct {
	*Commands
	DownloadDest    string
	DownloadChannel string
}

func (c *Commands) InitReleaseDownload(parent *cobra.Command) {
	r := &downloadOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "download [RELEASE_SEQUENCE]",
		Short:        "Download application manifests for a release.",
		SilenceUsage: true,
		Long: `Download application manifests for a release to a specified file or directory.

  - Downloads release as a .tgz file if no RELEASE_SEQUENCE specified
  - Can specify --channel to download the current release from that channel
  - Auto-generates filename as app-slug.tgz if no destination is provided

If no app is specified via --app flag, the app slug will be loaded from the .replicated config file.`,
		Example: `# Download latest release as autoci.tgz
replicated release download

# Download specific sequence
replicated release download 42 --output-file my-release.tgz

# Download current release from Unstable channel
replicated release download --channel Unstable

# Download a specific release to a directory
replicated release download 1 --output-dir ./manifests`,
		Args: cobra.MaximumNArgs(1),
	}
	parent.AddCommand(cmd)

	cmd.RunE = r.releaseDownload
	cmd.Flags().StringVarP(&r.DownloadDest, "dest", "d", "", "File or directory to which release should be downloaded. Auto-generated if not specified.")
	cmd.Flags().MarkHidden("dest")
	cmd.Flags().String("output-file", "", "Write a gzip archive to this file or - for stdout")
	cmd.Flags().String("output-dir", "", "Extract manifests to this directory")
	cmd.MarkFlagsMutuallyExclusive("output-file", "output-dir", "dest")
	cmd.Flags().StringVarP(&r.DownloadChannel, "channel", "c", "", "Download the current release from this channel (case sensitive)")
}

func (r *downloadOptions) releaseDownload(command *cobra.Command, args []string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	log := r.Progress()

	// Determine sequence to download
	var seq int64
	var err error

	if r.DownloadChannel != "" {
		// Download from channel
		if len(args) > 0 {
			return errors.New("cannot specify both sequence and --channel flag")
		}

		log.ActionWithSpinner("Finding channel %q", r.DownloadChannel)
		channel, err := r.API.GetChannelByName(command.Context(), r.AppID, r.DownloadChannel)
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrapf(err, "get channel %q", r.DownloadChannel)
		}

		if channel.ReleaseSequence == 0 {
			log.FinishSpinnerWithError()
			return errors.Errorf("channel %q has no releases", r.DownloadChannel)
		}

		seq = channel.ReleaseSequence
		log.FinishSpinner()
		log.ActionWithoutSpinner("Channel %q is at sequence %d", r.DownloadChannel, seq)
	} else if len(args) > 0 {
		// Use provided sequence
		seq, err = strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse sequence argument %q", args[0])
		}
	} else {
		// Download latest release
		log.ActionWithSpinner("Finding latest release")
		channels, err := r.API.ListChannels(command.Context(), r.AppID, "")
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "list channels to find latest release")
		}

		var latestSeq int64
		for _, channel := range channels {
			if channel.ReleaseSequence > latestSeq {
				latestSeq = channel.ReleaseSequence
			}
		}

		if latestSeq == 0 {
			log.FinishSpinnerWithError()
			return errors.New("no releases found")
		}

		seq = latestSeq
		log.FinishSpinner()
		log.ActionWithoutSpinner("Latest release is sequence %d", seq)
	}

	// Determine destination and whether to save as file or directory
	dest := r.DownloadDest
	saveAsFile := false

	if command.Flags().Changed("output-file") {
		dest, _ = command.Flags().GetString("output-file")
		if dest == "" {
			return errors.New("--output-file requires a path or -")
		}
		saveAsFile = true
	} else if command.Flags().Changed("output-dir") {
		dest, _ = command.Flags().GetString("output-dir")
		if dest == "" || dest == "-" {
			return errors.New("--output-dir requires a directory")
		}
	} else if dest == "" {
		// Auto-generate filename for .tgz
		dest = r.generateDownloadFilename()
		saveAsFile = true
	} else {
		// Check if dest is an existing directory or should be treated as a file
		destInfo, statErr := os.Stat(dest)
		if statErr == nil {
			// Path exists - check if it's a directory
			saveAsFile = !destInfo.IsDir()
		} else {
			// Path doesn't exist - determine intent based on file extension
			// If it has .tgz or .tar.gz extension, treat as file; otherwise treat as directory
			if filepath.Ext(dest) == ".tgz" || filepath.Ext(dest) == ".gz" {
				saveAsFile = true
			} else {
				saveAsFile = false
			}
		}
	}

	if saveAsFile {
		// Download as .tgz file
		log.ActionWithSpinner("Downloading Release %d as %s", seq, dest)
		if err := r.downloadReleaseArchive(command.Context(), seq, dest); err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "download release archive")
		}
		log.FinishSpinner()
		log.ActionWithoutSpinner("Release %d downloaded to %s", seq, dest)
	} else {
		// Unpack to directory
		log.ActionWithSpinner("Fetching Release %d", seq)
		release, err := r.API.GetRelease(command.Context(), r.AppID, seq)
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "get release")
		}
		log.FinishSpinner()

		log.ActionWithoutSpinner("Writing files to %s", dest)
		err = kotsrelease.Save(dest, release, log)
		if err != nil {
			return errors.Wrap(err, "save release")
		}
	}

	return nil
}

// generateDownloadFilename generates a filename like app-slug.tgz or app-slug-2.tgz if it exists
func (r *downloadOptions) generateDownloadFilename() string {
	base := r.AppSlug
	if base == "" {
		base = r.AppID
	}

	filename := fmt.Sprintf("%s.tgz", base)
	if _, err := os.Stat(filename); err == nil {
		// File exists, try with incrementing number
		for i := 2; i < 1000; i++ {
			filename = fmt.Sprintf("%s-%d.tgz", base, i)
			if _, err := os.Stat(filename); err != nil {
				break
			}
		}
	}

	return filename
}

// downloadReleaseArchive downloads the release archive (.tgz) from the API
func (r *downloadOptions) downloadReleaseArchive(ctx context.Context, seq int64, dest string) error {
	// Get release to find the download URL
	release, err := r.API.GetRelease(ctx, r.AppID, seq)
	if err != nil {
		return errors.Wrap(err, "get release")
	}

	// The release config is base64 encoded JSON, we need to get the raw archive
	// For now, we'll use the kotsrelease.Save to a temp dir then tar it up
	// TODO: Look for a direct archive download endpoint

	tempDir, err := os.MkdirTemp("", "replicated-download-*")
	if err != nil {
		return errors.Wrap(err, "create temp directory")
	}
	defer os.RemoveAll(tempDir)

	log := r.Progress()
	if err := kotsrelease.Save(tempDir, release, log); err != nil {
		return errors.Wrap(err, "save release to temp dir")
	}

	// Create tar.gz from the temp directory
	if dest == "-" {
		return writeArchive(tempDir, r.Stdout)
	}
	return tarDirectory(tempDir, dest)
}

// tarDirectory creates a .tgz archive from a directory
func tarDirectory(srcDir, destFile string) error {
	// Create the destination file
	outFile, err := os.Create(destFile)
	if err != nil {
		return errors.Wrapf(err, "create output file %s", destFile)
	}
	writeErr := writeArchive(srcDir, outFile)
	closeErr := outFile.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
func writeArchive(srcDir string, outFile io.Writer) error {

	// Create gzip writer
	gzipWriter := gzip.NewWriter(outFile)

	// Create tar writer
	tarWriter := tar.NewWriter(gzipWriter)

	// Walk the source directory
	walkErr := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Get relative path
		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return errors.Wrapf(err, "get relative path for %s", path)
		}

		// Skip the root directory itself
		if relPath == "." {
			return nil
		}

		// Create tar header
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return errors.Wrapf(err, "create tar header for %s", path)
		}
		header.Name = relPath

		// Write header
		if err := tarWriter.WriteHeader(header); err != nil {
			return errors.Wrapf(err, "write tar header for %s", path)
		}

		// If it's a file, write its contents
		if !info.IsDir() {
			file, err := os.Open(path)
			if err != nil {
				return errors.Wrapf(err, "open file %s", path)
			}
			defer file.Close()

			if _, err := io.Copy(tarWriter, file); err != nil {
				return errors.Wrapf(err, "write file %s to tar", path)
			}
		}

		return nil
	})
	tarErr := tarWriter.Close()
	gzipErr := gzipWriter.Close()
	if walkErr != nil {
		return walkErr
	}
	if tarErr != nil {
		return tarErr
	}
	return gzipErr
}
