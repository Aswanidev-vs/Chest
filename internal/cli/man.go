package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

type manTopic struct {
	Name        string
	Synopsis    string
	Description string
	Options     []string
	Examples    []string
	Walkthrough []string
	Concepts    []string
	SeeAlso     []string
}

var manTopics = map[string]manTopic{
	"chest": {
		Name:     "CHEST(1) - General Commands Manual",
		Synopsis: "chest [command] [flags] [arguments...]",
		Description: `CHEST is a high-speed, deterministic, cross-platform file organization,
indexing, and storage intelligence tool inspired by the Minecraft chest.

It provides rule-based sorting, continuous background folder monitoring,
fast concurrent fuzzy & content searching, safe reversible rollbacks,
and local SQLite metadata indexing.

Files are detected by content signature and enriched with embedded metadata
(EXIF dates, QuickTime creation times, PDF / Office / audio tags). The extractor
registry is open: custom formats can be added programmatically.`,
		Options: []string{
			"-h, --help       Show brief CLI help",
			"-v, --version    Show version and build info",
		},
		Examples: []string{
			"chest sort ~/Downloads               Organize downloads folder",
			"chest repl ~/Downloads               Build sorting rules interactively with live preview",
			"chest search \"report\" -e pdf         Search for PDF reports",
			"chest watch ~/Downloads              Continuously watch and sort incoming files",
			"chest undo                           Revert last file move operation",
			"chest stats                          Display storage distribution analytics",
			"chest man sort                       Show full manual page for sort command",
		},
		SeeAlso: []string{"sort", "repl", "search", "watch", "history", "undo", "index", "stats", "duplicates", "analyze", "completion", "plugin", "clean", "prune", "speedtest", "battery", "schedule", "rule"},
	},
	"sort": {
		Name:     "CHEST-SORT(1) - File Organization",
		Synopsis: "chest sort [directory] [flags]",
		Description: `Sorts files in target or current directory into organized compartments.
Evaluates built-in presets or user-defined custom rules with priority ranking.
Each file is signature-detected for its real format (magic bytes first, extension as
fallback) and enriched with embedded metadata (EXIF/photography dates, QuickTime
creation time, PDF / Office / audio tags) via built-in or custom extractors.
Supports dry-run preview and automatic creation of destination folders.`,
		Options: []string{
			"-t, --type           Sort files into category folders (Images, Videos, Documents...)",
			"-f, --format         Boolean flag (no value). Group files into folders by their detected format using content signatures (magic bytes first, extension as fallback), e.g. MP4/, MP3/, PNG/",
			"-s, --size           Sort files by size thresholds (Tiny, Small, Medium, Large, Huge)",
			"-d, --date           Sort files by date (default: modification year YYYY)",
			"--date-source        Date source for --date and date placeholders: modified (default), auto, taken, filename",
			"--date-granularity   Date folder granularity: year (default), month (Jan folders), day",
			"--month-format       Month folder format for --date and {month}: name (default, Jan), number (01)",
			"-p, --preset <name>  Apply built-in preset (downloads, media, developer, documents, photos)",
			"--rule <spec>        Custom rule on the fly (e.g. 'type=video && size>1GB -> Videos/Large')",
			"-i, --into <dir>     Base destination directory to move organized files into",
			"--name <name>        Move ALL matching files flat into one folder in the target dir (e.g. --name \"Anime\" -> Anime/*.mp4); cannot be combined with --into",
			"-n, --dry-run        Simulate organization without moving any files",
			"--json               With --dry-run, print the plan as JSON (operations, folders, conflicts)",
			"-y, --yes            Skip interactive confirmation prompt",
			"-c, --collision      Collision policy: skip, rename, replace, abort (default: auto-rename every occupied destination)",
			"--hash-collisions   Hash only files involved in a destination collision; skip identical content unless --keep-identical is passed, and auto-rename different content",
			"--keep-identical    With --hash-collisions, keep identical colliding files and assign them unique numbered names",
			"-H, --hidden         Include hidden files and folders",
			"--allow-system       Allow modifications in protected OS or system directories",
		},
		Examples: []string{
			"chest sort                           Sort current directory with default preset",
			"chest sort ~/Downloads -t -p media   Sort downloads using media preset into categories",
			"chest sort --dry-run                 Preview what files would be moved without changing anything",
			"chest sort --rule \"*.mkv -> Movies\" Move all MKV files to Movies folder",
			"chest sort --format                          Group by detected format -> MP4/, MP3/, PNG/ folders",
			"chest sort --format --hash-collisions         Skip identical collisions; different content gets (1), (2) names",
			"chest sort --format --hash-collisions --keep-identical  Keep identical collisions too, with unique numbered names",
			"chest sort --format --into \"out\"            Group by extension AND put all those folders inside ./out/",
			"chest sort -t --into \"Organized\"   Put all categorized folders inside ./Organized/",
			"chest sort -t --name \"Anime\"            Move all matched files flat into one folder named Anime",
			"chest sort --rule \"*.mp4 -> Anime\"    \"->\" = move into that folder; here only *.mp4 files go into Anime",
			"chest sort --date --date-granularity month        Group by modification year/month using month names, e.g. 2025/Jan/",
			"chest sort --date --date-granularity month --month-format number  Same grouping with numeric months, e.g. 2025/01/",
			"chest sort --date --date-source auto --date-granularity day --rule \"type=image -> Photos/{date}\"  Use embedded media date when available",
			"chest sort --rule \"format=gocut -> GoCutProjects\"  Route a custom registered format (e.g. .gocut GoCut projects) by content-detected format",
		},
		Concepts: []string{
			"CATEGORY MODES  -t/--type, -f/--format, -s/--size and -d/--date split a batch into MULTIPLE category folders (Images/, MP4/, Large Files/, 2024/, 2025/, 2026/). --date defaults to modification year; use --date-source auto and --date-granularity month|day for embedded media dates and finer folders. Month folders use names (2025/Jan/) by default; pass --month-format number for 2025/01/. --date-source filename mines dates from filenames (IMG_20230115_..., report_20250126.pdf).",
			"CONFIG FILE     A chest.toml discovered by walking up from the target (and ~/.chest/chest.toml) contributes [[rules]]; precedence is flags > --rule > project chest.toml > user chest.toml > preset. Validate any set with 'chest rule check'.",
			"METADATA RULES  Conditions can match embedded metadata fields: camera=, artist=, codec=, album=, genre=, title=, composer=, encoder=, software=, duration=, width=, height=, or meta.<key>= for anything else.",
			"CONFLICTS       Without --hash-collisions, every occupied destination (on disk or claimed in-plan) uses the selected policy and defaults to auto-renaming (photo (1).jpg). With --hash-collisions, only the conflicting files are hashed: identical content is skipped unless --keep-identical is passed, while different content is preserved as photo (1).jpg, photo (2).jpg, and so on. --dry-run shows a CONFLICTS block; --collision skip leaves the later file in place.",
			"FLAT MODES      --name <x> or --rule \"<matcher> -> <x>\" put matches into ONE folder. --name takes every matched file; --rule lets you choose WHICH files.",
			"WRAPPING        --into <dir> places any mode's folders inside <dir>, e.g. --format --into out -> out/MP4/f.mp4.",
			"RULE ARROW      In --rule, \"->\" means \"move into this folder\": the left side is what to match, the right side is the destination folder.",
			"FORMAT RULE     In --rule, extension= matches the filename extension while format= matches the content-detected format. Example: format=pdf -> MyPdfs routes a PDF even if its extension was renamed. Custom extractors can be registered so format= understands your own file types.",
		},
		SeeAlso: []string{"preset", "undo", "history", "watch"},
	},
	"repl": {
		Name:     "CHEST-REPL(1) - Interactive Rules Builder",
		Synopsis: "chest repl [directory] [flags]",
		Description: `Scans a directory once, then opens an interactive prompt for building a sort
rule set. Rules are added, edited and previewed in a loop; the plan is recomputed
from the current rules on every preview, so what you see is exactly what 'apply'
would do.

'preview' is strictly read-only: it renders the same dry-run report as 'sort
--dry-run' and never touches the filesystem. Only 'apply' moves files, and it
records history so the run can be reverted with 'chest undo'.

Rule sets can be saved to and loaded from ~/.chest/templates/<name>.toml.
Templates are stored as TOML rather than as rule strings, because rendering a
rule back to text cannot represent every field a preset rule can carry.

Protected system directories are refused outright; 'repl' has no
--allow-system escape hatch.`,
		Options: []string{
			"-p, --preset <name>  Start the session with a built-in preset (downloads, media, documents, developer, photos)",
			"-i, --into <dir>     Base destination directory for planned moves",
			"-r, --recursive      Include subdirectories in the scan",
			"-H, --hidden         Include hidden files and folders",
			"-x, --exclude <list>   Skip files or folders (e.g. '.git,node_modules')",
			"-c, --collision      Collision policy: skip, rename, replace, abort (default: auto-rename every occupied destination)",
			"-y, --yes            Skip the confirmation prompt on apply",
		},
		Examples: []string{
			"chest repl ~/Downloads                    Open the builder on the Downloads folder",
			"chest repl                                Open the builder on the current directory",
			"chest repl ~/Downloads -p media           Start from the media preset, then refine",
			"chest repl ~/Downloads --into Sorted      Preview moves into a Sorted/ base folder",
		},
		Walkthrough: []string{
			"",
			"BUILD - start broad, then check as you go. 'preview' never touches disk.",
			"",
			"  chest> add type=Video -> Videos",
			"  added type=Video -> Videos",
			"  chest> add type=Image -> Images",
			"  added type=Image -> Images",
			"  chest> list",
			"  2 rule(s):",
			"     1. type=Video -> Videos",
			"     2. type=Image -> Images",
			"  chest> preview",
			"  CHEST PLAN",
			"  ------------------------",
			"  bigvideo.mp4  TO: Videos/bigvideo.mp4   WHY: type = Video",
			"  movie.mp4     TO: Videos/movie.mp4      WHY: type = Video",
			"  photo.png     TO: Images/photo.png      WHY: type = Image",
			"  ------------------------",
			"  3 files would be moved.  No changes made.",
			"",
			"UPDATE - the priority trap. Rules are evaluated top to bottom and the FIRST",
			"match wins, so a narrow rule added after a broad one is dead code. Here the",
			"HiFi rule never fires, because rule 1 already claimed bigvideo.mp4:",
			"",
			"  chest> add type=Video && size>2MB -> Videos/HiFi",
			"  added type=Video && size>2MB -> Videos/HiFi",
			"  chest> preview",
			"  bigvideo.mp4  TO: Videos/bigvideo.mp4   WHY: type = Video   <-- still rule 1",
			"",
			"UPDATE - fix it by re-ordering: drop the broad rule, re-add narrow first.",
			"",
			"  chest> rm 1",
			"  removed rule 1 (1 remaining)",
			"  chest> add type=Video && size>2MB -> Videos/HiFi",
			"  chest> add type=Video -> Videos",
			"  chest> list",
			"  3 rule(s):",
			"     1. type=Image -> Images",
			"     2. type=Video && size>2MB -> Videos/HiFi",
			"     3. type=Video -> Videos",
			"  chest> preview",
			"  bigvideo.mp4  TO: Videos/HiFi/bigvideo.mp4  WHY: type = Video, size > 2MB",
			"  movie.mp4     TO: Videos/movie.mp4         WHY: type = Video",
			"",
			"UPDATE - change one rule in place. 'edit' keeps the rule's position and",
			"priority, so it never disturbs the order around it.",
			"",
			"  chest> edit 1 type=Image -> Photos/Screenshots",
			"  replaced rule 1 type=Image -> Photos/Screenshots",
			"",
			"REUSE - save the set, then load it into any other folder.",
			"",
			"  chest> save downloads-v2",
			"  saved 2 rule(s) to ~/.chest/templates/downloads-v2.toml",
			"  chest> templates",
			"  - downloads-v2",
			"  chest> load downloads-v2",
			"  loaded 2 rule(s) from template 'downloads-v2'",
			"",
			"COMMIT - 'apply' is the only command that moves files, and it records",
			"history so the run can be reverted with 'chest undo'.",
			"",
			"  chest> apply",
			"  3 file(s) will be moved.",
			"  Continue? [y/N]: y",
			"  [DONE] 3 file(s) organized into 3 folder(s).",
			"",
		},
		Concepts: []string{
			"COMMANDS      add/edit/rm change the rule set, list shows it, preset loads a bundle, scan re-reads the directory, preview renders the plan read-only, apply executes it, save/load/templates manage reusable rule sets, quit leaves.",
			"PRIORITY      Rules are evaluated top to bottom and the first match wins, so ORDER IS THE RULE. A specific rule must sit above the general one it refines; a narrow rule added below a broad rule never fires. 'edit' rewrites a rule in place without moving it, 'rm' then 'add' changes the order.",
			"RULE ARROW    Same syntax as 'sort --rule': the left side matches, '->' names the destination folder, e.g. add type=Video && size>1GB -> Videos/Large.",
			"SAFE PREVIEW  preview re-plans from scratch after every edit, so it always reflects the current rules. It creates no directories and moves nothing; only apply does, and only after confirmation.",
			"TEMPLATES     Saved under ~/.chest/templates as TOML, so rules keep fields that the rule-string syntax cannot express. Names may not contain path separators.",
		},
		SeeAlso: []string{"sort", "preset", "undo", "history"},
	},
	"search": {
		Name:     "CHEST-SEARCH(1) - Fast Multi-Core Search",
		Synopsis: "chest search [pattern] [path] [flags]",
		Description: `Performs high-speed concurrent filesystem search using parallel multi-core
directory traversal (fastwalk) and zero-allocation fuzzy matching (fzf/src/algo).
Supports both filename/path searching and streaming content grep with line numbers.`,
		Options: []string{
			"-c, --content <text>  Search inside file contents (streaming grep)",
			"-t, --type <cat>     Filter by category (image, video, document, code, archive...)",
			"-e, --ext <exts>     Comma-separated extension filter (e.g. 'go,md,png')",
			"-s, --size <cond>    Size condition (e.g. '>1GB', '<50MB', '=10KB')",
			"-m, --modified <val>  Modification time condition (e.g. '>30d', '<7d', '2026-01-01')",
			"-r, --regex          Treat pattern as a regular expression",
			"-x, --exact          Exact substring matching instead of fuzzy ranking",
			"-H, --hidden         Include hidden files in search",
			"-l, --limit <n>      Stop after returning n matches",
			"-j, --json           Output matches in machine-readable JSON",
		},
		Examples: []string{
			"chest search \"invoice\"              Fuzzy search for invoice across current directory",
			"chest search -t image --size \">5MB\" Find high-resolution images larger than 5MB",
			"chest search -c \"TODO\" internal/    Grep for TODO comments inside internal/ folder",
			"chest search \"*.mkv\" ~/Downloads    Find MKV video files in Downloads",
			"chest search -e go -j \"test\"        Output Go test files as JSON",
		},
		SeeAlso: []string{"sort", "index", "stats"},
	},
	"watch": {
		Name:     "CHEST-WATCH(1) - Continuous Directory Automation",
		Synopsis: "chest watch [directory] [flags]",
		Description: `Monitors target folder in real-time using filesystem notifications (fsnotify).
When incoming files finish downloading or are saved, CHEST immediately sorts them
into compartments according to chosen presets or rules.`,
		Options: []string{
			"-p, --preset <name>  Preset to apply (default: 'downloads')",
			"-r, --rule <spec>    Custom rule expression to apply",
			"-d, --debounce <dur>  Settle duration before moving file (default: 500ms)",
			"-n, --dry-run        Print actions without actually moving files",
			"--name <name>        Move ALL incoming matching files flat into one folder in the watched dir (e.g. --name \"Anime\" -> Anime/*.mp4)",
			"--allow-system       Allow monitoring and moving in protected system directories",
		},
		Examples: []string{
			"chest watch ~/Downloads             Continuously organize downloads as files arrive",
			"chest watch ~/Downloads -p media    Watch and sort downloads using media preset",
			"chest watch ~/Desktop --rule \"*.png -> Screenshots\" Auto-move screenshot files",
			"chest watch ~/Downloads --name \"Anime\"   Watch and dump every incoming file flat into a folder named Anime",
		},
		SeeAlso: []string{"sort", "preset"},
	},
	"undo": {
		Name:     "CHEST-UNDO(1) - Operation Rollback",
		Synopsis: "chest undo [operation-id] [flags]",
		Description: `Reverses previous file organization operations, restoring moved files back
to their exact original paths. Checks for destination file existence and source path
availability before modifying filesystem.

Subcommand 'cache' manages the undo history store (~/.chest/history.json).
Use 'chest undo cache' to view cache info or '--clear' to wipe all history.`,
		Options: []string{
			"[operation-id]       Specific history ID to undo (default: latest active run)",
			"--allow-system       Allow undo restoring into protected system directories",
			"cache                Show undo cache info (stored operations count)",
			"cache --clear        Permanently delete all undo history",
		},
		Examples: []string{
			"chest undo                           Undo the most recent organization run",
			"chest undo 3                         Undo specific operation run with ID #3",
			"chest undo cache                     Show how many operations are stored",
			"chest undo cache --clear             Wipe all undo history permanently",
		},
		SeeAlso: []string{"history", "sort", "clean"},
	},
	"history": {
		Name:     "CHEST-HISTORY(1) - Organization Log",
		Synopsis: "chest history",
		Description: `Displays chronological log of previous organization operations, including
timestamp, target directory, count of moved files, and current status (Complete / Undone).`,
		Options: []string{},
		Examples: []string{
			"chest history                        View table of previous organization runs",
		},
		SeeAlso: []string{"undo", "sort"},
	},
	"index": {
		Name:     "CHEST-INDEX(1) - Metadata Indexing",
		Synopsis: "chest index [path] [flags]",
		Description: `Scans target directory and stores file metadata, sizes, categories, and
optional cryptographic SHA256 hashes inside local SQLite database (~/.chest/index.db).
Enables fast offline storage intelligence without cloud dependency.

Re-indexing also prunes rows for files that no longer exist on disk or are now
covered by --except, keeping the cache free of stale paths.`,
		Options: []string{
			"--hash               Compute SHA256 hashes during indexing",
			"--clear              Clear cached index records from SQLite files table",
			"--except <dir,glob>  Exclude directories/files from the scan (comma-separated, globs allowed)",
		},
		Examples: []string{
			"chest index ~/Documents              Index documents folder metadata",
			"chest index ~/Downloads --hash       Index downloads and calculate hashes",
			"chest index ~/Projects --except node_modules,venv   Skip noisy dirs",
			"chest index --clear                  Empty cached index records",
		},
		SeeAlso: []string{"stats", "duplicates", "analyze", "clean"},
	},
	"stats": {
		Name:     "CHEST-STATS(1) - Storage Analytics",
		Synopsis: "chest stats [path] [flags]",
		Description: `Displays aggregated storage analytics from local index: total file count,
total storage volume, breakdown per category (Images, Videos, Documents, Code...),
and top largest files consuming disk space (reported with absolute paths).

A scoped stats run always re-indexes that folder first (auto-refresh). A bare
run re-populates an empty cache from the current directory instead of reporting
all zeros, and --refresh forces a fresh re-scan with stale/excluded-row purge.`,
		Options: []string{
			"--except <dir,glob>  Exclude directories/files from the scan (comma-separated, globs allowed)",
			"--refresh            Force a fresh re-index (with stale/excluded-row purge) before reporting",
		},
		Examples: []string{
			"chest stats                          Display cached storage analytics",
			"chest stats ~/Downloads              Auto-refresh Downloads and show its breakdown",
			"chest stats --refresh                Force refresh of the current directory",
			"chest stats ~/Projects --except node_modules   Skip noisy directories",
		},
		SeeAlso: []string{"index", "analyze", "duplicates"},
	},
	"duplicates": {
		Name:     "CHEST-DUPLICATES(1) - Duplicate Detection",
		Synopsis: "chest duplicates [path] [--except dir,glob]",
		Description: `Locates byte-identical files using cryptographic SHA256 hashes.
Groups candidates first by exact file size, then calculates hashes to guarantee
100% accurate duplicate detection. Read-only operation; never deletes files automatically.
Use --except to skip directories/files (e.g. node_modules, vendored deps) so large,
noisy subtrees never get hashed during the scan. Excluded paths are also removed
from any previously-indexed rows on re-index. Reading/analytics commands
(stats, analyze, duplicates) resolve paths case-insensitively on macOS/Windows.`,
		Options: []string{
			"--except <dir,glob>  Exclude directories/files from the scan (comma-separated, globs allowed)",
		},
		Examples: []string{
			"chest duplicates                     Check for duplicates in indexed files",
			"chest duplicates ~/Downloads         Index and find duplicates in Downloads",
			"chest duplicates ~/Projects --except node_modules,venv,.git   Skip noise dirs",
		},
		SeeAlso: []string{"index", "analyze"},
	},
	"analyze": {
		Name:     "CHEST-ANALYZE(1) - Storage Health Audit",
		Synopsis: "chest analyze [path] [flags]",
		Description: `Generates a comprehensive read-only intelligence report: storage volume,
duplicate candidate sets, stale/old files (>180 days since last modification),
empty 0-byte files, and largest storage consumers (reported with absolute paths).

A scoped analyze run always re-indexes that folder first (auto-refresh). A bare
run re-populates an empty cache from the current directory instead of reporting
all zeros, and --refresh forces a fresh re-scan with stale/excluded-row purge.`,
		Options: []string{
			"--except <dir,glob>  Exclude directories/files from the scan (comma-separated, globs allowed)",
			"--refresh            Force a fresh re-index (with stale/excluded-row purge) before reporting",
		},
		Examples: []string{
			"chest analyze ~/Downloads              Auto-refresh and audit Downloads",
			"chest analyze ~/Downloads --refresh    Force a fresh audit with purge",
			"chest analyze --except node_modules    Skip noisy directories",
		},
		SeeAlso: []string{"stats", "duplicates", "index"},
	},
	"plugin": {
		Name:     "CHEST-PLUGIN(1) - External Plugin Management",
		Synopsis: "chest plugin [command] [args...]",
		Description: `Manages CHEST external-process plugins. Plugins run as isolated processes
via hashicorp/go-plugin over RPC, exposing custom file classifiers, rules,
or rich metadata inspection (format sniffing, embedded dates, extra fields)
without touching the core binary. Capabilities: classifier, metadata, rule.`,
		Options: []string{
			"list                 List all installed plugins in ~/.chest/plugins",
			"info <name>          View detailed capabilities, version, and author",
			"install <dir>        Install a plugin directory containing binary and manifest.json",
			"remove <name>        Uninstall a plugin",
		},
		Examples: []string{
			"chest plugin list                    Show installed plugins",
			"chest plugin install ./my-plugin     Install plugin from local directory",
			"chest plugin info anime              View info on 'anime' plugin",
			"chest plugin remove anime            Uninstall plugin",
		},
		SeeAlso: []string{"sort", "preset"},
	},
	"clean": {
		Name:     "CHEST-CLEAN(1) - Cache & Database Cleanup",
		Synopsis: "chest clean [flags]",
		Description: `Empties cached index records from SQLite files table or deletes the database
file completely from disk. Requires interactive y/N confirmation before executing.
Use -y/--yes flag to bypass the prompt in scripts or automation.
Use --history to also delete the undo history file (~/.chest/history.json).`,
		Options: []string{
			"--all                Completely delete ~/.chest/index.db file",
			"--history            Also delete ~/.chest/history.json undo history",
			"-y, --yes            Skip confirmation prompt",
		},
		Examples: []string{
			"chest clean                          Empty cached file records (with confirmation)",
			"chest clean -y                       Empty cached records without asking",
			"chest clean --history                Clear index records and undo history",
			"chest clean --all                    Remove ~/.chest/index.db database file",
			"chest clean --all -y                 Remove database file without asking",
			"chest clean --history --all -y       Remove index database and undo history without asking",
		},
		SeeAlso: []string{"index", "undo", "prune"},
	},
	"prune": {
		Name:     "CHEST-PRUNE(1) - Media File Cleanup",
		Synopsis: "chest prune [path] [flags]",
		Description: `Finds junk media files (old or zero-byte images, videos and audio) under a
folder and removes them only when explicitly asked. A run always prints a
warning and, without -y/--yes, asks for confirmation; with no action flag it
is a read-only preview.

Protected system directories are refused outright, with no --allow-system
override. --quarantine moves matched files into a staging folder and records
history, so 'chest undo' restores every file. --delete is permanent and always
needs a typed DELETE confirmation; -y/--yes only skips the preceding y/N prompt.
Deleted files are not recorded in undo history.`,
		Options: []string{
			"--types <list>       Media types to consider: image,video,audio (default: all)",
			"--older-than <age>   Select media older than 90d, 2w, 6m, 1y, or a Go duration (720h)",
			"--zero-byte          Select zero-byte media files",
			"--except <list>      Comma-separated dirs/globs to skip (same rules as index)",
			"--quarantine <dir>   Move matched files here; undoable (cannot be inside the scanned path)",
			"--delete             Permanently delete; always needs typed DELETE",
			"-y, --yes            Skip the y/N prompt (delete still requires typed DELETE)",
		},
		Examples: []string{
			"chest prune ~/Pictures --older-than 90d              Preview old media files",
			"chest prune ~/Pictures --zero-byte --quarantine ./Review  Stage empty files for review",
			"chest prune ~/Videos --types video --older-than 1y --except Archive",
			"chest prune ~/Pictures --older-than 1y --delete --yes   Permanent delete (still typed DELETE)",
		},
		Concepts: []string{
			"SAFETY  Every invocation prints a warning. Without -y/--yes the plan is shown and a y/N prompt follows; answering anything else aborts with no changes.",
			"PREVIEW  With neither --quarantine nor --delete, prune only scans and reports. At least one selector (--older-than or --zero-byte) is required so a bare run cannot select every media file.",
			"DATES  --older-than uses the embedded media date when one is available, otherwise the modification time. --types filters by media category, not by extension alone.",
			"REVERSIBILITY  Quarantine records one undo entry for the whole batch; 'chest undo' restores all of it. Delete never records an entry, because a deleted file cannot be restored.",
		},
		SeeAlso: []string{"clean", "duplicates", "undo", "sort"},
	},
	"completion": {
		Name:     "CHEST-COMPLETION(1) - Shell Tab Completion",
		Synopsis: "chest completion [shell] [--install] [--output <file>]",
		Description: `Give your shell tab-completion for chest, so you can type "chest s" and press
Tab to complete to sort, or "chest sort --p" and let it complete --preset - the
same autocomplete you get with git or docker.

The recommended setup is a one-liner:
    chest completion --install
which detects your shell, writes the script to the standard location for that
shell, and adds the load line to your shell profile, so completion loads in every
new terminal session. If detection can't tell (for example on Windows), pass the
shell explicitly:
    chest completion zsh --install

Without --install the script for the chosen shell is printed to stdout so you can
inspect it or save it wherever you like. The script is what the shell runs to
complete chest; it is only needed once, and regenerating it is harmless.`,
		Options: []string{
			"-s, --shell <name>    Shell to generate for: bash, zsh, fish (auto-detected when using --install)",
			"-i, --install         Detect your shell (or use the shell argument) and install completion permanently",
			"-o, --output <file>   Write the completion script to this file instead of stdout",
		},
		Examples: []string{
			"chest completion --install             Detect your shell, install, and wire it up (recommended)",
			"chest completion zsh --install         Install zsh completion permanently",
			"chest completion fish --install        Install fish completion permanently",
			"chest completion bash > _chest         Save the bash completion script to a file",
			"chest completion zsh -o _chest         Write the zsh script to a custom path",
		},
		SeeAlso: []string{"watch", "man"},
	},
	"update": {
		Name:     "CHEST-UPDATE(1) - Self-Update",
		Synopsis: "chest update",
		Description: `Updates CHEST to the latest published version.

Runs the Go toolchain's "go install" on the CHEST source module, which rebuilds
the binary from source and replaces the copy in your Go bin directory. A live
progress spinner is shown while the update runs. Because the currently running
process has already loaded the old binary, restart CHEST after the update to
start using the new version.

Requires the Go toolchain installed and available on your PATH.`,
		Options: []string{
			"-h, --help          Show brief CLI help for update",
		},
		Examples: []string{
			"chest update                      Update CHEST to the latest published version",
		},
		SeeAlso: []string{"version", "man"},
	},
	"speedtest": {
		Name:     "CHEST-SPEEDTEST(1) - Network and Disk Speed Test",
		Synopsis: "chest speedtest [flags]",
		Description: `Measure network or disk performance from the terminal, no API key required.
NETWORK - two independent tests shown in a comparison table:
  - Ookla      real speedtest.net protocol: nearest server, multi-stream DL/UL, latency/jitter (accurate)
  - Cloudflare  stdlib test against speed.cloudflare.com (reference)
DISK - use --disk for disk benchmark mode: sequential read/write MB/s and random 4K IOPS on a private temp file (direct/unbuffered I/O where supported).
Use --ookla or --cloudflare to run only one. Use --json for machine output.`,
		Options: []string{
			"--ookla              Run only the Ookla (speedtest.net) test",
			"--cloudflare         Run only the Cloudflare test",
			"--disk               Run a local disk read/write benchmark (seq MB/s + random 4K IOPS)",
			"--disk-path <dir>    Directory for the disk benchmark (default: system temp)",
			"--disk-size <MiB>    Disk benchmark test-file size in MiB (max 8192)",
			"-j, --json           Output results as machine-readable JSON",
			"-h, --help           Show brief CLI help",
		},
		Examples: []string{
			"chest speedtest                        Run both net tests and compare",
			"chest speedtest --ookla               Only the accurate Ookla test",
			"chest speedtest --cloudflare          Only the quick Cloudflare test",
			"chest speedtest --disk                Run the local disk benchmark",
			"chest speedtest --disk --disk-path /mnt/data --disk-size 1024",
			"chest speedtest --json                Machine-readable JSON output",
		},
		SeeAlso: []string{"update", "man"},
	},
	"battery": {
		Name:     "CHEST-BATTERY(1) - Battery Monitoring",
		Synopsis: "chest battery [flags]",
		Description: `Read battery state from the operating system and report it.

MEASURED versus ESTIMATED matters more here than in most commands, and the two
are never mixed:
  - Charge percentage, mains state, time remaining, capacity, health and cycle
    count are measured, wherever the platform reports them. A field the platform
    cannot supply is omitted rather than shown as zero.
  - Drain rate is an ESTIMATE derived from change in charge over a window, and
    is only produced when the window is long enough to mean something. Battery
    charge is reported in whole percentage points, so a window shorter than the
    platform's quantum is refused rather than answered with a confident number.

PLATFORM SUPPORT
  Windows  GetSystemPowerStatus for charge, mains state and the OS time
           estimate, plus the battery class driver (IOCTL_BATTERY_QUERY_INFORMATION
           and IOCTL_BATTERY_QUERY_STATUS) for cycle count, full and design
           capacity, health, wattage, voltage and present charge. The driver is
           read unprivileged; no elevation is required.
  Linux    /sys/class/power_supply: the above plus temperature where the driver
           exposes it.
  macOS    ioreg AppleSmartBattery.

  Where the firmware declines to estimate a time remaining, one is derived from
  the driver's present capacity over its present rate, and only while discharging.

HISTORY
  Readings are appended to ~/.chest/battery.db with --record. That file is
  deliberately separate from the file index, so 'chest clean --all' cannot
  destroy it. 'chest clean --battery' clears it, and is never implied by --all.

  Period reports are cut in UTC, and each one states its coverage. A range in
  which the sampler ran for two hours is reported as such rather than presented
  as a description of the month.

  Per-application figures are ESTIMATES apportioned from measured CPU and I/O
  activity. No platform reports per-application battery use to an unprivileged
  process, so this command does not claim to. A lit display, a wireless radio
  and thermal management draw real power at near-zero CPU and are invisible to
  this method.`,
		Options: []string{
			"--record               Append each reading to the battery history database",
			"--seconds <duration>   Measure over this long instead of taking a single reading",
			"--realtime             Redraw the reading in place until Ctrl+C",
			"--daemon               Keep recording in the foreground until Ctrl+C",
			"--interval <duration>  Sampling interval while measuring (default 2s, floored at 5s by the sampler)",
			"--json                 Output as machine-readable JSON",
			"--low <pct>            Report charge at or below this percentage as low (0-100, 0 disables)",
			"--fail-under <pct>     Exit 3 when charge is at or below this percentage (0-100, 0 disables)",
			"--apps                 Per-application activity apportioned from CPU and I/O (ESTIMATE; needs a window)",
			"--top <n>              How many applications to list with --apps (default 5, minimum 1)",
			"--day                  Report the current UTC day from history",
			"--week                 Report the current ISO week from history",
			"--month                Report the current calendar month from history",
			"--year                 Report the current calendar year from history",
			"--db <path>            Path to the history database (default ~/.chest/battery.db)",
			"-h, --help             Show brief CLI help",
		},
		Examples: []string{
			"chest battery                          One reading: charge, power state, time left",
			"chest battery --json                   Machine-readable output",
			"chest battery --realtime               Live reading, redrawn in place",
			"chest battery --seconds 10m            Measure a real drain rate over ten minutes",
			"chest battery --record --seconds 1h    Record an hour of readings to history",
			"chest battery --record --daemon        Record until Ctrl+C, then report with --day",
			"chest battery --day --apps             Today, with per-application activity",
			"chest battery --week --top 10          This ISO week, ten applications",
			"chest battery --low 20                 Mark charge at or below 20% as low",
			"chest battery --fail-under 15          Exit 3 when charge is at or below 15%",
		},
		SeeAlso: []string{"speedtest", "clean", "watch", "man"},
	},
	"schedule": {
		Name:     "CHEST-SCHEDULE(1) - Scheduled Organizing",
		Synopsis: "chest schedule <add|list|remove|run-now> [flags] [directory]",
		Description: `Runs organization jobs periodically without a foreground process. Schedules live in
~/.chest/schedules.toml and are registered with the OS scheduler: crontab on Linux/macOS,
schtasks on Windows (daily cron expressions). Use --print-cron to get the crontab line
without installing anything.`,
		Options: []string{
			"--cron <expr>        5-field cron expression (minute hour dom month dow)",
			"--preset <name>      Preset the scheduled run applies",
			"--rule <spec>        Rule the scheduled run applies (repeatable)",
			"--name <name>        Human label for the schedule",
			"--print-cron         Print the crontab line instead of installing",
		},
		Examples: []string{
			"chest schedule add --cron \"0 2 * * *\" --preset downloads ~/Downloads   Nightly sort of Downloads",
			"chest schedule add --cron \"0 */6 * * *\" --rule \"*.tmp -> Temp\" ~/Downloads   Every six hours",
			"chest schedule list                  Show registered schedules",
			"chest schedule run-now s1            Run a schedule immediately",
			"chest schedule remove s1             Unregister and delete a schedule",
		},
		SeeAlso: []string{"sort", "watch", "undo"},
	},
	"rule": {
		Name:     "CHEST-RULE(1) - Rule Validation",
		Synopsis: "chest rule check [directory] [flags]",
		Description: `Validates the rule set that would apply to a directory — flags, presets, and any
chest.toml discovered by walking up from the target — without scanning or moving files.
Reports problems that would otherwise be silently ignored at evaluation time, such as
unparseable size values and unsupported field/operator combinations.`,
		Examples: []string{
			"chest rule check ~/Downloads -p media               Validate a preset",
			"chest rule check . --rule \"name =~ '[unclosed' -> Images\"   Catch the invalid regex",
			"chest rule check ~/Code                              Validate discovered chest.toml rules",
		},
		SeeAlso: []string{"sort", "repl"},
	},
	"plan": {
		Name:     "CHEST-PLAN(1) - Plan Artifacts",
		Synopsis: "chest plan [path] [flags] | chest plan apply <plan.json> | chest plan diff <a.json> <b.json>",
		Description: `Turns a sorting plan into a reviewable, replayable JSON artifact.

'chest plan --out' runs the same scan, classify and plan pipeline as 'chest sort' but is
strictly read-only: it never creates a folder and never moves a file. 'chest plan apply'
executes a saved plan after confirmation, re-validating every source first and refusing the
whole batch if any source has moved. 'chest plan diff' compares two saved plans and reports
added, removed and changed operations.

Applying a plan records history, so 'chest undo' reverts it.`,
		Options: []string{
			"-t, --type           Sort files into category folders",
			"-f, --format         Group by content-detected format",
			"-s, --size           Group by size thresholds",
			"-d, --date           Group by date (see --date-source / --date-granularity)",
			"-p, --preset <name>  Apply a built-in preset",
			"-r, --rule <spec>    Custom rule (repeatable)",
			"-i, --into <dir>     Custom destination root",
			"--name <dir>         Flat destination folder (cannot combine with --into)",
			"--date-source <src>  modified (default), auto, taken, filename",
			"--date-granularity   year (default), month, day",
			"--month-format       name (default, Jan), number (01)",
			"-r, --recursive      Include subdirectories",
			"-x, --exclude <list>  Exclude files or folders (comma-separated)",
			"--hidden             Include hidden files",
			"--collision <policy>  skip, rename, replace, abort",
			"--follow-symlinks    Follow symbolic links",
			"--allow-system       Allow protected OS or system directories",
			"--out <file>         Write the plan JSON to FILE (default: stdout)",
			"-y, --yes            Skip confirmation (apply only)",
		},
		Examples: []string{
			"chest plan ~/Downloads -p media --out plan.json   Save a plan without touching files",
			"chest plan . --rule \"type=video -> Videos\" --out plan.json",
			"chest plan apply plan.json    Execute the saved plan (asks first)",
			"chest plan diff before.json after.json",
		},
		SeeAlso: []string{"sort", "undo", "rule"},
	},
	"rename": {
		Name:     "CHEST-RENAME(1) - Batch Rename",
		Synopsis: "chest rename [directory] --to <template> [flags]",
		Description: `Renames files in place using a template, without ever moving a file between
directories. Every scanned file is renamed to the --to template, which accepts the same
placeholders CHEST uses for destinations.

  {ext}    lowercase extension without its dot, e.g. jpg — write "photo.{ext}"
  {date}   year, year-month or year-month-day depending on --date-granularity
  {year}   four digit year
  {month}  month, as Jan or 01 depending on --month-format
  {day}    two digit day of month

The template must not contain path separators. Where --to produces a name that is already
taken, the collision policy decides; the default walks the "photo (1).jpg" chain so nothing
is ever overwritten silently. Renames are recorded in history, so 'chest undo' restores the
original names exactly.`,
		Options: []string{
			"--to <template>      Rename template (required), e.g. \"{year}-{month}-{day}.{ext}\"",
			"--date-source <src>  modified (default), auto, taken, filename",
			"--date-granularity   year (default), month, day",
			"--month-format       name (default), number",
			"--collision <policy>  skip, rename (default), replace, abort",
			"-t, --type           Rename only files matching this category",
			"-f, --format         Rename only files of this detected format",
			"-s, --size           Rename only files in this size bucket",
			"-d, --date           Rename only files in this date bucket",
			"-p, --preset <name>  Rename only files matched by a preset",
			"--rule <spec>        Custom rule selecting which files to rename (repeatable)",
			"-n, --dry-run        Preview renames without touching disk",
			"-r, --recursive      Include subdirectories",
			"-x, --exclude <list>  Exclude files or folders",
			"-v, --verbose        Detailed output",
			"-q, --quiet          Minimal output",
			"--hidden             Include hidden files",
			"--follow-symlinks    Follow symbolic links",
			"--allow-system       Allow protected OS or system directories",
			"--json               Output the rename plan as JSON",
		},
		Examples: []string{
			"chest rename . --to \"{year}-{month}-{day}.{ext}\" --date-source filename",
			"chest rename ~/Pictures -r --to \"IMG_{year}{month}{day}.{ext}\" --date-source filename",
			"chest rename Downloads --to \"{year}-{month}.{ext}\" --rule \"ext=jpg -> Photos\"",
			"chest rename . --to \"scan-{year}.{ext}\" --dry-run",
		},
		SeeAlso: []string{"sort", "undo"},
	},
	"manifest": {
		Name:     "CHEST-MANIFEST(1) - Hash Inventory",
		Synopsis: "chest manifest <directory> [flags]",
		Description: `Hashes a directory into a SHA-256 inventory so a later 'chest verify' can prove
the files are unchanged. The manifest is byte-reproducible: it carries no run timestamp, so
regenerating it for an unchanged tree produces an identical file.

Read-only — the manifest command never modifies what it scans. Files larger than --max-size
are recorded as skipped and reported, never silently dropped. A manifest written inside the
tree it describes is excluded from its own inventory.`,
		Options: []string{
			"-o, --out <file>     Write the manifest to FILE (default: stdout)",
			"--csv                Emit CSV instead of JSON",
			"--max-size <size>    Skip hashing files larger than this (default 500MB)",
			"-x, --exclude <list>  Exclude files or folders (comma-separated)",
		},
		Examples: []string{
			"chest manifest ~/Documents --out manifest.json",
			"chest manifest . --csv --out manifest.csv",
			"chest manifest /backup --max-size 2GB",
		},
		SeeAlso: []string{"verify", "duplicates"},
	},
	"verify": {
		Name:     "CHEST-VERIFY(1) - Integrity Check",
		Synopsis: "chest verify <directory> --manifest <file> [flags]",
		Description: `Re-hashes a directory and compares it against a manifest produced by
'chest manifest', reporting each file as OK, MODIFIED, MISSING, or ADDED.

Exits 0 when everything matches, and 4 when any file differs, so a script can tell "the backup
drifted" apart from "verify could not run". Files over --max-size are reported as UNCHECKED
rather than silently passed. Read-only: verify never modifies the files it checks.`,
		Options: []string{
			"--manifest <file>    Manifest document to verify against (required)",
			"--max-size <size>    Skip hashing files larger than this (default 500MB)",
			"-x, --exclude <list>  Exclude files or folders (comma-separated)",
			"--json               Output the result as JSON",
			"--csv                Output the result as CSV",
			"--out <file>         Write the machine-readable report to FILE",
		},
		Examples: []string{
			"chest verify . --manifest manifest.json",
			"chest verify /backup --manifest manifest.json -x node_modules",
			"chest verify . --manifest manifest.json --json --out verify.json",
		},
		SeeAlso: []string{"manifest", "duplicates"},
	},
	"doctor": {
		Name:     "CHEST-DOCTOR(1) - Health Check",
		Synopsis: "chest doctor [path] [flags]",
		Description: `One read-only health check over CHEST's own state: whether the index still matches
disk, whether recorded history can still be undone, unreadable directories, broken symlinks,
registered schedules, and whether the resolved rule set for a directory is valid.

Doctor opens the index read-only and never writes to it. Warnings alone exit 0; pass --strict
to fail when anything is wrong, for use in scripts.`,
		Options: []string{
			"--strict             Exit non-zero when any check fails",
			"--json               Output the findings as JSON",
			"--csv                Output the findings as CSV",
			"--out <file>         Write the machine-readable report to FILE",
			"-x, --exclude <list>  Exclude files or folders (comma-separated)",
		},
		Examples: []string{
			"chest doctor              Check the current directory",
			"chest doctor ~/Downloads --strict",
			"chest doctor --json --out health.json",
		},
		SeeAlso: []string{"index", "history", "rule"},
	},
	"tree": {
		Name:     "CHEST-TREE(1) - Directory Tree",
		Synopsis: "chest tree [path] [flags]",
		Description: `Draws a directory as a box-drawing tree with rolled-up sizes and proportional
bars, so the largest folders are visible at a glance. Reads directory entries only — no file
contents are opened, so it stays fast on large trees.

Read-only and symlink-safe. When --depth truncates the walk, the output states what was left
unread rather than implying the tree was complete. .git is skipped by default through the
implicit list; --implicit, --explicit and --remove maintain the saved lists in
~/.chest/tree_flags.toml.`,
		Options: []string{
			"--depth <n>          How many levels to descend (default 3)",
			"--sort <field>       size (default) or name",
			"--json               Output the tree as JSON",
			"-x, --exclude <names>  Skip this run only: comma-separated or listed after the flag",
			"--implicit <names>    Save names to skip on every run (.git is already there)",
			"--explicit <names>    Save names to draw even when implicit or excluded",
			"--remove <names>      Drop names from the saved implicit/explicit lists",
		},
		Examples: []string{
			"chest tree ~/Downloads --depth 2",
			"chest tree . --sort name",
			"chest tree . --json --out tree.json",
			"chest tree ./ --exclude node_modules .mimocode",
			"chest tree ./ --implicit node_modules",
		},
		SeeAlso: []string{"stats", "analyze"},
	},
	"checkpoint": {
		Name:     "CHEST-CHECKPOINT(1) - History Markers",
		Synopsis: "chest checkpoint [name] [flags] | chest checkpoint list",
		Description: `Records a named marker at the current position in the undo history. A checkpoint moves
no files by itself; it exists so that later work can be reverted as one batch.

'chest undo --to <label>' then reverts every operation recorded after that label as a single
atomic batch: the whole batch is validated first, and if any file cannot be restored nothing
is moved at all.

Checkpoints survive history pruning, so a label stays usable even as older entries age out.`,
		Options: []string{
			"-n, --name <label>   Label for the checkpoint (may also be given positionally)",
			"--json               Output the checkpoint list as JSON",
			"--csv                Output the checkpoint list as CSV",
			"--out <file>         Write the checkpoint list to FILE",
		},
		Examples: []string{
			"chest checkpoint --name before-cleanup",
			"chest checkpoint before-import",
			"chest undo --to before-cleanup",
			"chest checkpoint list",
		},
		SeeAlso: []string{"undo", "history"},
	},
	"preset": {
		Name:     "CHEST-PRESET(1) - Built-in Presets",
		Synopsis: "chest preset [flags]",
		Description: `Lists the built-in sorting presets. A preset is a named bundle of rules that can be
passed to 'chest sort --preset' to organize a directory without writing any rules by hand.

Built-in presets: downloads, media, documents, developer, photos.`,
		Options: []string{},
		Examples: []string{
			"chest preset                      List available presets",
			"chest sort ~/Downloads -p downloads",
		},
		SeeAlso: []string{"sort", "repl"},
	},
	"version": {
		Name:        "CHEST-VERSION(1) - Version Information",
		Synopsis:    "chest version",
		Description: `Prints the CHEST version and the platform it was built for.`,
		Options:     []string{},
		Examples: []string{
			"chest version",
		},
		SeeAlso: []string{"update"},
	},
}

func newManCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "man [command]",
		Short: "Display manual page with detailed explanation and examples (like Linux man)",
		Long: `Display manual documentation for CHEST and its subcommands, formatted in
traditional Unix man page style with Synopsis, Description, Options, and Examples.`,
		Example: `  chest man
  chest man sort
  chest man search
  chest man watch
  chest man plugin`,
		Run: func(cmd *cobra.Command, args []string) {
			topicName := "chest"
			if len(args) > 0 {
				topicName = strings.ToLower(strings.TrimSpace(args[0]))
			}

			topic, ok := manTopics[topicName]
			if !ok {
				fmt.Printf("\x1b[38;5;196mNo manual entry for '%s'.\x1b[0m\n", topicName)
				fmt.Println("Available manual topics:")
				for k := range manTopics {
					fmt.Printf("  • %s\n", k)
				}
				return
			}

			printManPage(topic)
		},
	}
}

// splitFlagDesc separates a flag from its description.
//
// The topics align these by hand, so the two are joined by a run of two or
// more spaces. That run is where the alignment goes, and it is collapsed here
// rather than counted a second time by the printer.
func splitFlagDesc(opt string) (name, desc string) {
	opt = strings.TrimSpace(opt)
	if i := strings.Index(opt, "  "); i > 0 {
		return strings.TrimSpace(opt[:i]), strings.TrimSpace(opt[i:])
	}
	return opt, ""
}

// renderManOptions prints a topic's OPTIONS block.
//
// Each topic hand-aligns its own options to its own idea of how wide a flag
// column should be. Padding them again to a width unrelated to the topic is
// what left the descriptions in a ragged column, so the name and the
// description are separated once here and the column is sized to the flags this
// topic actually has.
func renderManOptions(w io.Writer, options []string) {
	type option struct{ name, desc string }
	opts := make([]option, 0, len(options))
	width := 0
	for _, opt := range options {
		name, desc := splitFlagDesc(opt)
		if len(name) > width {
			width = len(name)
		}
		opts = append(opts, option{name, desc})
	}

	// One very long flag must not drag every other description across the
	// screen, so the column is capped and a flag too wide for it takes its
	// description on the line below instead.
	const maxFlagCol = 26
	if width > maxFlagCol {
		width = maxFlagCol
	}

	for _, o := range opts {
		switch {
		case o.desc == "":
			fmt.Fprintf(w, "    %s%s%s\n", chestGold, o.name, chestReset)
		case len(o.name) > width:
			fmt.Fprintf(w, "    %s%s%s\n", chestGold, o.name, chestReset)
			fmt.Fprintf(w, "        %s\n", o.desc)
		default:
			fmt.Fprintf(w, "    %s%-*s%s  %s\n", chestGold, width, o.name, chestReset, o.desc)
		}
	}
}

func printManPage(t manTopic) {
	bold := "\x1b[1m"
	reset := "\x1b[0m"
	cyan := "\x1b[38;5;75m"
	green := "\x1b[38;5;114m"
	dim := "\x1b[38;5;246m"

	fmt.Printf("\n%s%s%s\n\n", bold, t.Name, reset)

	fmt.Printf("%sNAME%s\n", bold, reset)
	fmt.Printf("    %s\n\n", t.Synopsis)

	fmt.Printf("%sSYNOPSIS%s\n", bold, reset)
	fmt.Printf("    %s%s%s\n\n", cyan, t.Synopsis, reset)

	fmt.Printf("%sDESCRIPTION%s\n", bold, reset)
	for _, line := range strings.Split(t.Description, "\n") {
		fmt.Printf("    %s\n", line)
	}
	fmt.Println()

	if len(t.Options) > 0 {
		fmt.Printf("%sOPTIONS%s\n", bold, reset)
		renderManOptions(os.Stdout, t.Options)
		fmt.Println()
	}

	if len(t.Examples) > 0 {
		fmt.Printf("%sEXAMPLES%s\n", bold, reset)
		for _, ex := range t.Examples {
			parts := strings.SplitN(ex, "  ", 2)
			cmdPart := parts[0]
			descPart := ""
			if len(parts) == 2 {
				descPart = strings.TrimSpace(parts[1])
			}

			fmt.Printf("    %s$ %s%s\n", green, cmdPart, reset)
			if descPart != "" {
				fmt.Printf("        %s%s%s\n\n", dim, descPart, reset)
			} else {
				fmt.Println()
			}
		}
	}

	if len(t.Walkthrough) > 0 {
		fmt.Printf("%sWALKTHROUGH%s\n", bold, reset)
		for _, line := range t.Walkthrough {
			fmt.Printf("    %s%s%s\n", cyan, line, reset)
		}
		fmt.Println()
	}

	if len(t.Concepts) > 0 {
		fmt.Printf("%sCONCEPTS%s\n", bold, reset)
		for _, c := range t.Concepts {
			fmt.Printf("    %s\n", c)
		}
		fmt.Println()
	}

	if len(t.SeeAlso) > 0 {
		fmt.Printf("%sSEE ALSO%s\n", bold, reset)
		var linked []string
		for _, sa := range t.SeeAlso {
			linked = append(linked, fmt.Sprintf("%schest-%s%s(1)", cyan, sa, reset))
		}
		fmt.Printf("    %s\n\n", strings.Join(linked, ", "))
	}
}
