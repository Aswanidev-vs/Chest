package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Aswanidev-vs/chest/internal/classifier"
	"github.com/Aswanidev-vs/chest/internal/filesystem"
	"github.com/Aswanidev-vs/chest/internal/history"
	"github.com/Aswanidev-vs/chest/internal/models"
	"github.com/Aswanidev-vs/chest/internal/scanner"
	"github.com/spf13/cobra"
)

// pruneCandidate is one media file that matched the selection criteria. The
// reason is kept for the preview so a user can see why each file was picked.
type pruneCandidate struct {
	Path   string
	Size   int64
	Reason string
}

func newPruneCmd() *cobra.Command {
	var (
		typesArg      []string
		olderThanArg  string
		zeroByte      bool
		except        []string
		quarantineDir string
		deleteFiles   bool
		yes           bool
	)

	cmd := &cobra.Command{
		Use:   "prune [path]",
		Short: "Remove unwanted media files with a warning and a reversible default",
		Long: `Find junk media files (old or zero-byte images, videos and audio) under a
folder. Preview is the default: nothing changes until --quarantine or --delete
is passed. Quarantine moves files into a staging folder and records history so
'chest undo' restores them; --delete is permanent and needs a typed confirmation.
Protected system directories are always refused, with no --allow-system override.`,
		Example: `  chest prune ~/Pictures --older-than 90d
  chest prune ~/Pictures --zero-byte --quarantine ./Review
  chest prune ~/Pictures --types video --older-than 1y --delete --yes`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 0 {
				root = args[0]
			}
			root = filepath.Clean(root)
			w := cmd.OutOrStdout()
			in := bufio.NewReader(cmd.InOrStdin())

			if quarantineDir != "" && deleteFiles {
				return errors.New("--quarantine and --delete cannot be used together")
			}
			if olderThanArg == "" && !zeroByte {
				return errors.New("nothing to prune: pass --older-than and/or --zero-byte")
			}

			// Refusing a protected path outright is the "media files, not system
			// files" guarantee. Unlike sort/watch there is deliberately no
			// --allow-system escape hatch on this command.
			absRoot, err := filepath.Abs(root)
			if err != nil {
				return fmt.Errorf("invalid path %q: %w", root, err)
			}
			if isSys, reason := filesystem.IsSystemPath(absRoot); isSys {
				return fmt.Errorf("access denied: '%s' is located in protected %s.\nCHEST restricts prune to user media folders", root, reason)
			}
			if !filesystem.IsDirectory(absRoot) {
				return fmt.Errorf("'%s' is not a directory", root)
			}

			typeSet, err := parsePruneTypes(typesArg)
			if err != nil {
				return err
			}
			var cutoff time.Time
			if olderThanArg != "" {
				age, err := parsePruneAge(olderThanArg)
				if err != nil {
					return err
				}
				cutoff = time.Now().Add(-age)
			}

			var qAbs string
			if quarantineDir != "" {
				qAbs, err = filepath.Abs(filepath.Clean(quarantineDir))
				if err != nil {
					return fmt.Errorf("invalid quarantine directory: %w", err)
				}
				// Staging inside the scanned tree makes the staged files
				// candidates on the next run, growing the folder forever.
				if pathInsideDir(absRoot, qAbs) {
					return fmt.Errorf("quarantine directory '%s' must be outside the scanned path '%s'", qAbs, absRoot)
				}
				if isSys, reason := filesystem.IsSystemPath(qAbs); isSys {
					return fmt.Errorf("refusing to quarantine into protected %s", reason)
				}
			}

			files, err := scanner.New(scanner.ScanOptions{
				Recursive:    true,
				Exclusions:   except,
				ExtractDates: true,
			}).Scan(absRoot)
			if err != nil {
				return fmt.Errorf("scan failed: %w", err)
			}

			var candidates []pruneCandidate
			for _, f := range files {
				if !typeSet[f.Category] {
					continue
				}
				var reasons []string
				if zeroByte && f.Size == 0 {
					reasons = append(reasons, "zero bytes")
				}
				if !cutoff.IsZero() {
					date := f.ModTime
					if f.TakenDate != nil {
						date = *f.TakenDate
					}
					if date.Before(cutoff) {
						reasons = append(reasons, "older than "+olderThanArg)
					}
				}
				if len(reasons) == 0 {
					continue
				}
				candidates = append(candidates, pruneCandidate{
					Path:   f.Path,
					Size:   f.Size,
					Reason: strings.Join(reasons, ", "),
				})
			}

			// Every invocation warns, including a preview: choosing the wrong
			// folder is the main risk here, and a preview is where that is
			// cheapest to notice.
			action := "PREVIEW — no changes will be made"
			switch {
			case deleteFiles:
				action = "PERMANENT DELETE — this cannot be undone"
			case quarantineDir != "":
				action = "QUARANTINE — nothing is deleted; files can be restored with 'chest undo'"
			}
			fmt.Fprintf(w, "\x1b[1;38;5;214m⚠ PRUNE: %d media file(s) matched. %s.\x1b[0m\n\n", len(candidates), action)
			if len(candidates) == 0 {
				fmt.Fprintln(w, "No files matched. No changes made.")
				return nil
			}
			for i, c := range candidates {
				if i == prunePreviewLimit {
					fmt.Fprintf(w, "  ... and %d more\n", len(candidates)-prunePreviewLimit)
					break
				}
				fmt.Fprintf(w, "  %s  (%s, %s)\n", c.Path, pruneSize(c.Size), c.Reason)
			}

			if !deleteFiles && quarantineDir == "" {
				fmt.Fprintln(w, "\nNo action requested: pass --quarantine or --delete to act. No changes made.")
				return nil
			}

			what := fmt.Sprintf("%d file(s) will be MOVED into %s", len(candidates), qAbs)
			if deleteFiles {
				what = fmt.Sprintf("%d file(s) will be PERMANENTLY DELETED", len(candidates))
			}
			confirmed, err := confirmPrune(in, w, what, yes)
			if err != nil || !confirmed {
				return err
			}
			if deleteFiles {
				if !confirmPruneDelete(in, w, len(candidates)) {
					return nil
				}
			}

			if deleteFiles {
				return executePruneDelete(w, candidates)
			}
			return executePruneQuarantine(w, absRoot, qAbs, candidates)
		},
	}

	cmd.Flags().StringSliceVar(&typesArg, "types", nil, "Media types to consider: image,video,audio (default: all)")
	cmd.Flags().StringVar(&olderThanArg, "older-than", "", "Select media older than this age, e.g. 90d, 2w, 1y, or a Go duration such as 720h")
	cmd.Flags().BoolVar(&zeroByte, "zero-byte", false, "Select zero-byte media files")
	cmd.Flags().StringSliceVar(&except, "except", nil, "Comma-separated directories/files to skip (glob patterns allowed)")
	cmd.Flags().StringVar(&quarantineDir, "quarantine", "", "Move matched files into this directory (recorded in history, undoable)")
	cmd.Flags().BoolVar(&deleteFiles, "delete", false, "Permanently delete matched files (always requires typing DELETE; not undoable)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the y/N prompt (delete still requires typing DELETE)")
	return cmd
}

const prunePreviewLimit = 20

var pruneAgePattern = regexp.MustCompile(`^(\d+)(d|w|m|y)$`)

// parsePruneAge accepts human ages (90d, 2w, 6m, 1y) as well as Go durations.
func parsePruneAge(value string) (time.Duration, error) {
	s := strings.ToLower(strings.TrimSpace(value))
	if m := pruneAgePattern.FindStringSubmatch(s); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil || n == 0 {
			return 0, fmt.Errorf("invalid --older-than %q: age must be positive", value)
		}
		day := 24 * time.Hour
		switch m[2] {
		case "w":
			day *= 7
		case "m":
			day *= 30
		case "y":
			day *= 365
		}
		return time.Duration(n) * day, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid --older-than %q: use e.g. 90d, 2w, 1y or 720h", value)
	}
	return d, nil
}

func parsePruneTypes(args []string) (map[string]bool, error) {
	set := make(map[string]bool)
	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			name := strings.ToLower(strings.TrimSpace(part))
			if name == "" {
				continue
			}
			switch name {
			case "image":
				set[classifier.TypeImage] = true
			case "video":
				set[classifier.TypeVideo] = true
			case "audio":
				set[classifier.TypeAudio] = true
			default:
				return nil, fmt.Errorf("invalid media type %q: use image, video or audio", part)
			}
		}
	}
	if len(set) == 0 {
		set[classifier.TypeImage] = true
		set[classifier.TypeVideo] = true
		set[classifier.TypeAudio] = true
	}
	return set, nil
}

func pruneSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// confirmPrune always prints the warning, then skips the prompt only when -y
// was given. Keeping the write here means a silent -y run is still loud about
// what it is about to do.
func confirmPrune(in *bufio.Reader, out io.Writer, what string, yes bool) (bool, error) {
	fmt.Fprintf(out, "\x1b[1;38;5;214m⚠ %s.\x1b[0m\n", what)
	if yes {
		return true, nil
	}
	fmt.Fprint(out, "Continue? [y/N]: ")
	line, err := in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	resp := strings.ToLower(strings.TrimSpace(line))
	if resp != "y" && resp != "yes" {
		fmt.Fprintln(out, "Operation aborted.")
		return false, nil
	}
	return true, nil
}

// confirmPruneDelete is a second, typed gate. -y skips a yes/no prompt, not an
// informed consent to permanent deletion.
func confirmPruneDelete(in *bufio.Reader, out io.Writer, count int) bool {
	fmt.Fprintf(out, "\x1b[1;38;5;196m⚠ %d file(s) will be permanently deleted. Type DELETE to confirm: \x1b[0m", count)
	line, _ := in.ReadString('\n')
	if strings.TrimSpace(line) != "DELETE" {
		fmt.Fprintln(out, "\nOperation aborted.")
		return false
	}
	return true
}

func executePruneQuarantine(w io.Writer, root, quarantineDir string, candidates []pruneCandidate) error {
	if err := filesystem.EnsureDir(quarantineDir); err != nil {
		return fmt.Errorf("failed creating quarantine directory: %w", err)
	}
	hist, err := history.DefaultManager()
	if err != nil {
		return fmt.Errorf("failed opening undo history: %w", err)
	}

	var (
		ops  []models.HistoryOperation
		errs []string
	)
	for _, c := range candidates {
		if !filesystem.Exists(c.Path) {
			errs = append(errs, c.Path+" no longer exists")
			continue
		}
		dst := filesystem.ResolveCollision(filepath.Join(quarantineDir, filepath.Base(c.Path)))
		if err := filesystem.MoveFile(c.Path, dst); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", c.Path, err))
			continue
		}
		ops = append(ops, models.HistoryOperation{
			OriginalSource: c.Path,
			Destination:    dst,
			Reason:         "prune: " + c.Reason,
		})
	}

	if len(ops) == 0 {
		fmt.Fprint(w, "\n\x1b[38;5;214m⚠ No files were moved.\x1b[0m\n")
		for _, e := range errs {
			fmt.Fprintf(w, "  \x1b[38;5;196m✖ %s\x1b[0m\n", e)
		}
		return nil
	}
	entry, err := hist.Record(root, ops, errs...)
	if err != nil {
		return fmt.Errorf("failed recording undo history: %w", err)
	}
	fmt.Fprintf(w, "\n\x1b[1;38;5;82m✔ Quarantined %d file(s)\x1b[0m into \x1b[38;5;220m%s\x1b[0m\n", len(ops), quarantineDir)
	fmt.Fprintf(w, "  \x1b[38;5;246mRecorded as history #%d — restore every file with 'chest undo'.\x1b[0m\n", entry.ID)
	for _, e := range errs {
		fmt.Fprintf(w, "  \x1b[38;5;196m✖ %s\x1b[0m\n", e)
	}
	return nil
}

func executePruneDelete(w io.Writer, candidates []pruneCandidate) error {
	var (
		removed int
		errs    []string
	)
	for _, c := range candidates {
		if !filesystem.Exists(c.Path) {
			errs = append(errs, c.Path+" no longer exists")
			continue
		}
		if err := os.Remove(c.Path); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", c.Path, err))
			continue
		}
		removed++
	}
	fmt.Fprintf(w, "\n\x1b[1;38;5;82m✔ Permanently deleted %d file(s).\x1b[0m\n", removed)
	fmt.Fprintln(w, "  Deleted files are not recorded in history and cannot be undone.")
	for _, e := range errs {
		fmt.Fprintf(w, "  \x1b[38;5;196m✖ %s\x1b[0m\n", e)
	}
	return nil
}
