package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ku5ic/claude-kit/go/internal/cache"
)

// Paths are the kit's fixed locations, resolved by ResolvePaths.
type Paths struct {
	Root      string // kit root: $CLAUDE_PLUGIN_ROOT, else the parent of the binary's bin/
	ClaudeDir string // Claude Code's config dir: $CLAUDE_CONFIG_DIR, else ~/.claude
	Base      string // Root/kit.yml
	Overlay   string // ClaudeDir/claude-kit.local.yml
	Settings  string // ClaudeDir/settings.json, whose pluginConfigs hold the /config options
	Manifest  string // Root/.claude-plugin/plugin.json, which declares them
}

func (p Paths) LogDir() string      { return filepath.Join(p.ClaudeDir, "logs") }
func (p Paths) CacheDir() string    { return filepath.Join(p.ClaudeDir, "cache") }
func (p Paths) ScratchHome() string { return filepath.Join(p.ClaudeDir, "scratch") }
func (p Paths) PlansHome() string   { return filepath.Join(p.ClaudeDir, "plans") }

// LogFile is the JSONL log called name.
func (p Paths) LogFile(name string) string { return filepath.Join(p.LogDir(), name+".jsonl") }

// ScratchRegistry lists every project scratch dir, for scratch-rotate.
func (p Paths) ScratchRegistry() string { return filepath.Join(p.LogDir(), "scratch-registry.txt") }

// SessionFile is cache.SessionPath under p's cache dir.
func (p Paths) SessionFile(kind, session string, parts ...string) string {
	return cache.SessionPath(p.CacheDir(), kind, session, parts...)
}

// ResolvePaths reads the environment. exe is the running binary's path,
// used only when CLAUDE_PLUGIN_ROOT is unset.
func ResolvePaths(exe string) (Paths, error) {
	root := os.Getenv("CLAUDE_PLUGIN_ROOT")
	if root == "" {
		return ResolveCheckout(exe)
	}
	return pathsAt(root)
}

// ResolveCheckout is ResolvePaths rooted at the tree holding exe, for what
// must read the checkout: a hook's process has CLAUDE_PLUGIN_ROOT set to the
// installed plugin.
func ResolveCheckout(exe string) (Paths, error) {
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return Paths{}, fmt.Errorf("resolve kit root from %s: %w", exe, err)
	}
	return pathsAt(filepath.Dir(filepath.Dir(resolved)))
}

func pathsAt(root string) (Paths, error) {
	claudeDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if claudeDir == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return Paths{}, fmt.Errorf("resolve home: %w", err)
		}
		claudeDir = filepath.Join(userHome, ".claude")
	}
	return Paths{
		Root:      root,
		ClaudeDir: claudeDir,
		Base:      filepath.Join(root, "kit.yml"),
		Overlay:   filepath.Join(claudeDir, "claude-kit.local.yml"),
		Settings:  filepath.Join(claudeDir, "settings.json"),
		Manifest:  filepath.Join(root, ".claude-plugin", "plugin.json"),
	}, nil
}

// Warning is a problem in one config file that doesn't stop loading, such as
// an unknown key.
type Warning struct {
	File string
	Err  error
}

func (w Warning) String() string { return w.File + ": " + w.Err.Error() }

// removesNothing warns that path's !item is on no earlier list.
func removesNothing(path, item string) Warning {
	return Warning{path, fmt.Errorf("%s removes nothing: no earlier list holds it", item)}
}

// Load reads kit.yml and what overlays merges over it, the preset, the
// overlay, and the /config options, each over the last: maps merge and
// sequences append, and a "!x" item removes x (mergeNode names the
// exceptions).
// Each file is also decoded strictly on its own, and what that rejects comes
// back as warnings naming the file. The result is cached on disk until any
// file cacheKey names changes, since every hook call would otherwise pay the
// parse.
func Load(p Paths) (*Config, []Warning, error) {
	file, key := p.ConfigCache(), cacheKey(p)
	if file == "" || key == "" {
		return load(p)
	}
	if cfg, warnings, ok := loadCached(file, key); ok {
		return cfg, warnings, nil
	}
	cfg, warnings, err := load(p)
	if err == nil {
		storeCached(file, key, cfg, warnings)
	}
	return cfg, warnings, err
}

// LoadBase reads kit.yml alone, for what must not vary by machine.
func LoadBase(p Paths) (*Config, []Warning, error) {
	p.Overlay, p.Settings = "", ""
	return load(p)
}

func load(p Paths) (*Config, []Warning, error) {
	m, err := mergeLayers(p)
	warnings := m.warnings
	if err == nil {
		err = m.decodeErr
	}
	if err != nil {
		return nil, warnings, err
	}
	cfg := m.cfg
	cfg.Tag, cfg.From = "base", p.Base
	cfg.OverlayIgnored, cfg.OptionsIgnored = overlayIgnored(p, m.layers), m.optionsIgnored
	applyDefaults(&cfg)
	cfg.resolveReply()
	if len(m.layers) > 0 {
		cfg.Tag, cfg.From = "merged", userFile(p, m.layers)
		cfg.OverlayInstalls = overlayInstalls(p, m.layers)
	}
	patterns, bad := cfg.compileInstalls(p)
	cfg.installs = &installPatterns{patterns, bad}
	cfg.KitNotes = m.kitNotes
	for _, err := range append(cfg.keyProblems(), cfg.missingNotes(p.Root)...) {
		file := cfg.From
		if file == p.Base {
			file = baseOwner(m.parts, err)
		}
		warnings = append(warnings, Warning{file, err})
	}
	return &cfg, append(warnings, bad...), nil
}

// merged is kit.yml and kit.d/, whose files are parts, with layers merged over
// them: the document, and cfg, that decoded. decodeErr is why it doesn't, and
// optionsIgnored whether any /config option was left out.
type merged struct {
	node           *yaml.Node
	cfg            Config
	parts, layers  []layer
	warnings       []Warning
	decodeErr      error
	optionsIgnored bool
	kitNotes       []string
}

// mergeLayers reads kit.yml and merges overlays over it. When the result doesn't
// decode, it's kit.yml alone, with a warning for each user layer left out,
// since losing the overlay beats losing every guard's lists.
func mergeLayers(p Paths) (merged, error) {
	base, parts, warnings, err := readBase(p)
	if err != nil {
		return merged{warnings: warnings}, err
	}
	options, optionWarnings := pluginOptions(p)
	layers, layerWarnings := overlays(p, options)
	m := merged{node: base, parts: parts, warnings: slices.Concat(warnings, optionWarnings, layerWarnings), kitNotes: kitNotes(parts)}
	for _, l := range layers {
		for _, item := range mergeNode(base, l.node) {
			m.warnings = append(m.warnings, removesNothing(l.path, item))
		}
	}
	// Last, so /config wins, and a row knows what the others set.
	node, errs := optionsNode(options, base)
	for _, err := range errs {
		m.warnings = append(m.warnings, Warning{p.Settings, err})
	}
	if node != nil {
		mergeNode(base, node)
		layers = append(layers, layer{p.Settings, node})
	}
	m.layers = layers
	m.optionsIgnored = len(optionWarnings) > 0 || len(errs) > 0
	m.decodeErr = m.node.Decode(&m.cfg)
	if m.decodeErr != nil && len(layers) > 0 {
		// mergeNode rewrote base in place, so it's read again.
		if m.node, m.parts, _, err = readBase(p); err != nil {
			return m, err
		}
		m.cfg, m.layers, m.optionsIgnored = Config{}, nil, m.optionsIgnored || node != nil
		if m.decodeErr = m.node.Decode(&m.cfg); m.decodeErr == nil {
			m.warnings = append(m.warnings, leftOut(p, layers)...)
		}
	}
	if m.decodeErr != nil {
		m.decodeErr = fmt.Errorf("decode %s: %w", p.Base, m.decodeErr)
	}
	return m, nil
}

// leftOut is a warning for each of layers that is the user's, when none of
// them merges with kit.yml.
func leftOut(p Paths, layers []layer) []Warning {
	user := func(l layer) bool { return l.path == p.Overlay || l.path == p.Settings }
	ignored := "ignored"
	if slices.ContainsFunc(layers, func(l layer) bool { return !user(l) }) {
		ignored += ", with the preset"
	}
	var warnings []Warning
	for _, l := range layers {
		if user(l) {
			warnings = append(warnings, Warning{l.path, errors.New(ignored + ": the overlay and /config options don't merge with kit.yml, so only kit.yml applies")})
		}
	}
	return warnings
}

// overlayInstalls is how many global_installs entries the user's overlay
// adds: mergeNode appends its list to kit.yml's, after the preset's, and
// no /config row adds to it.
func overlayInstalls(p Paths, layers []layer) int {
	i := overlayIndex(p, layers)
	if i < 0 {
		return 0
	}
	if seq := mappingValue(layers[i].node, "global_installs"); seq != nil && seq.Kind == yaml.SequenceNode {
		return len(seq.Content)
	}
	return 0
}

// keyProblems is every key's own validation problem.
func (c *Config) keyProblems() []error {
	return slices.Concat(c.unknownDisables(), c.RuleNotes.problems(), c.ReplyLimits.negatives(), c.Slop.problems(), c.Attribution.problems(), c.Claims.problems(),
		c.SizeBudgets.problems(), c.WeakenedChecks.problems(), c.PackageLookups.problems(), c.dropEmptyEditCmds(), c.pickerProblems())
}

// userFile is the file a merged config's warnings name: the overlay when
// it's among layers, else settings.json, whose /config options pick a preset
// or set a key.
func userFile(p Paths, layers []layer) string {
	if overlayIndex(p, layers) >= 0 {
		return p.Overlay
	}
	return p.Settings
}

// layer is one file merged over kit.yml.
type layer struct {
	path string
	node *yaml.Node
}

// overlays are what's merged over kit.yml before the /config options, in
// order: the preset, then the overlay. The preset is the one the options
// pick, else the overlay's. A file that's missing adds nothing, and one that
// can't be read is a warning.
func overlays(p Paths, options map[string]any) ([]layer, []Warning) {
	overlay, warnings, err := readNode(p.Overlay)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		warnings = append(warnings, Warning{p.Overlay, fmt.Errorf("ignored: %w", err)})
	}
	from, name := p.Settings, ""
	if picked, ok := options["preset"]; ok {
		name = fmt.Sprint(picked)
	}
	if name == "" && overlay != nil {
		if picked := mappingValue(overlay, "preset"); picked != nil {
			from, name = p.Overlay, picked.Value
		}
	}
	var out []layer
	if name != "" {
		preset, presetWarnings := presetLayer(p, from, name)
		warnings = append(warnings, presetWarnings...)
		out = append(out, preset...)
	}
	if overlay != nil {
		out = append(out, layer{p.Overlay, overlay})
	}
	return out, warnings
}

// presetLayer is the preset called name, which the file from picked.
func presetLayer(p Paths, from, name string) ([]layer, []Warning) {
	path := p.presetFile(name)
	preset, warnings, err := readNode(path)
	switch {
	case err == nil:
		return []layer{{path, preset}}, warnings
	case path == "" || errors.Is(err, os.ErrNotExist):
		return nil, []Warning{{from, fmt.Errorf("preset: no preset %q under %s", name, filepath.Join(p.Root, "presets"))}}
	default:
		return nil, []Warning{{path, fmt.Errorf("ignored: %w", err)}}
	}
}

// presetName is what a preset may be called: a file name, never a path.
var presetName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// presetFile is <root>/presets/<name>.yml, "" for a name that isn't one.
func (p Paths) presetFile(name string) string {
	if !presetName.MatchString(name) {
		return ""
	}
	return filepath.Join(p.Root, "presets", name+".yml")
}

// Merged returns the effective merged document, for `kit config`: each
// top-level key carries a line comment naming the files that set it, and a
// picker key shows the value in force.
func Merged(p Paths) (*yaml.Node, error) {
	m, err := mergeLayers(p)
	if err != nil {
		return nil, err
	}
	base := m.node
	sources := map[string][]string{}
	for _, l := range append(m.parts, m.layers...) {
		for i := 0; i+1 < len(l.node.Content); i += 2 {
			key := l.node.Content[i].Value
			sources[key] = append(sources[key], baseName(l.path))
		}
	}
	if m.decodeErr == nil {
		for _, p := range m.cfg.pickers() {
			if value := mappingValue(base, p.key); value != nil && p.value != p.pick() {
				value.Value = p.pick()
			}
		}
	}
	for i := 0; i+1 < len(base.Content); i += 2 {
		key, value := base.Content[i], base.Content[i+1]
		// The encoder drops a key's line comment before a flow-style value.
		target := key
		if value.Style&yaml.FlowStyle != 0 {
			target = value
		}
		target.LineComment = strings.Join(sources[key.Value], ", ")
	}
	return base, nil
}

// ReceiptOnFailures is true when kit.yml's receipt hides a clean pass.
func (c *Config) ReceiptOnFailures() bool { return c.Receipt == "failures" }

// StepPauses are step_pause's values: stop after each plan step, after the
// whole plan, or never. Receipts are receipt's, and EasyReads easy_read's,
// whose limits go/internal/compress holds. Exported for the test that holds
// plugin.json's /config choices to them. replySlacks are reply_slack's, with
// their percent, which only the overlay sets.
var (
	StepPauses  = []string{"step", "plan", "off"}
	Receipts    = []string{"all", "failures"}
	EasyReads   = []string{"light", "standard", "strict", "off"}
	replySlacks = map[string]int{"none": 0, "25%": 25, "50%": 50, "100%": 100}
)

// picker is a key whose value is one of a list, and what applies when it's
// unset or not in the list.
type picker struct {
	key, value, fallback string
	values               []string
}

// pick is the value in force.
func (p picker) pick() string {
	if slices.Contains(p.values, p.value) {
		return p.value
	}
	return p.fallback
}

func (c *Config) pickers() []picker {
	return []picker{
		{"step_pause", c.StepPause, "step", StepPauses},
		{"receipt", c.Receipt, "all", Receipts},
		{"reply_length", c.ReplyLength, "explanatory", slices.Sorted(maps.Keys(c.ReplyLimits.Modes))},
		{"reply_slack", c.ReplySlack, "50%", slices.Sorted(maps.Keys(replySlacks))},
		{"easy_read", c.EasyRead, "standard", EasyReads},
	}
}

// picked is the value in force for the picker key.
func (c *Config) picked(key string) string {
	pickers := c.pickers()
	return pickers[slices.IndexFunc(pickers, func(p picker) bool { return p.key == key })].pick()
}

// Pause is step_pause, "step" when it's unset or not one of StepPauses.
func (c *Config) Pause() string { return c.picked("step_pause") }

// Reading is easy_read, how strictly a text is held to how it reads, and
// "standard" when it's unset or not one of EasyReads.
func (c *Config) Reading() string { return c.picked("easy_read") }

// ReadsTexts is false when easy_read turns the reading check off.
func (c *Config) ReadsTexts() bool { return c.Reading() != "off" }

// pickerProblems is a warning for each picker key holding a value outside
// its list.
func (c *Config) pickerProblems() []error {
	var errs []error
	for _, p := range c.pickers() {
		if p.value != "" && !slices.Contains(p.values, p.value) {
			errs = append(errs, fmt.Errorf("%s: %q isn't one of %s, so %s applies", p.key, p.value, strings.Join(p.values, ", "), p.fallback))
		}
	}
	return errs
}

// resolveReply sets the reply_length mode's targets and the slack.
func (c *Config) resolveReply() {
	l := &c.ReplyLimits
	l.Mode = c.picked("reply_length")
	l.Chat, l.Explain = l.Modes[l.Mode].Chat, l.Modes[l.Mode].Explain
	l.Slack = replySlacks[c.picked("reply_slack")]
}

func applyDefaults(cfg *Config) {
	if cfg.LogMaxLines == 0 {
		cfg.LogMaxLines = 10000
	}
	if cfg.GateTimeout == 0 {
		cfg.GateTimeout = 90
	}
	// 0 would empty every scratch folder each day.
	if cfg.ScratchDays < 1 {
		cfg.ScratchDays = 14
	}
}

// readNode returns the top-level mapping of a YAML file, and what
// validate warns of in it.
func readNode(path string) (*yaml.Node, []Warning, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(doc.Content) == 0 {
		return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}, validate(path, data), nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("parse %s: top level is not a mapping", path)
	}
	return root, validate(path, data), nil
}

func validate(path string, data []byte) []Warning {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var cfg Config
	err := dec.Decode(&cfg)
	var typeErr *yaml.TypeError
	switch {
	case err == nil, errors.Is(err, io.EOF): // io.EOF: empty or only comments
		return nil
	case errors.As(err, &typeErr):
		warnings := make([]Warning, 0, len(typeErr.Errors))
		for _, msg := range typeErr.Errors {
			warnings = append(warnings, Warning{path, errors.New(msg)})
		}
		return warnings
	default:
		return []Warning{{path, err}}
	}
}
