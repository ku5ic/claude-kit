package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// pluginOptions are the /config options plugin.json's userConfig declares, as
// Claude Code saved them under pluginConfigs in the user's settings.json, for
// each one that isn't at its manifest default. Managed settings aren't read:
// the kit has no team policy layer.
func pluginOptions(p Paths) (map[string]any, []Warning) {
	declared, name := manifestOptions(p.Manifest)
	if name == "" || p.Settings == "" {
		return nil, nil
	}
	data, err := os.ReadFile(p.Settings)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	var settings struct {
		EnabledPlugins map[string]bool `json:"enabledPlugins"`
		PluginConfigs  map[string]struct {
			Options map[string]any `json:"options"`
		} `json:"pluginConfigs"`
	}
	if err == nil {
		err = json.Unmarshal(data, &settings)
	}
	if err != nil {
		return nil, []Warning{{p.Settings, fmt.Errorf("ignored: %w", err)}}
	}
	ids := slices.DeleteFunc(slices.Collect(maps.Keys(settings.PluginConfigs)), func(id string) bool { return !strings.HasPrefix(id, name+"@") })
	id, err := kitEntry(ids, name+"@inline", installedCopy(p.Root, name), settings.EnabledPlugins)
	if err != nil {
		return nil, []Warning{{p.Settings, err}}
	}
	if id == "" {
		return nil, nil
	}
	options := settings.PluginConfigs[id].Options
	maps.DeleteFunc(options, func(key string, value any) bool {
		def, ok := declared[key]
		return !ok || reflect.DeepEqual(value, def)
	})
	return options, nil
}

// installedCopy is whether root is a copy of the plugin called name that
// Claude Code installed, at cache/<marketplace>/<name>/<version>.
func installedCopy(root, name string) bool {
	plugin := filepath.Dir(root)
	return filepath.Base(plugin) == name && filepath.Base(filepath.Dir(filepath.Dir(plugin))) == "cache"
}

// kitEntry is the one of ids, the pluginConfigs entries naming the kit,
// that applies. inline is the entry Claude Code saves for a --plugin-dir
// session: a checkout reads it first, and an installed copy never does. An
// entry left by another marketplace yields to the enabled one. "" for none,
// an error for several.
func kitEntry(ids []string, inline string, installed bool, enabled map[string]bool) (string, error) {
	switch {
	case installed:
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == inline })
	case slices.Contains(ids, inline):
		return inline, nil
	}
	if on := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !enabled[id] }); len(ids) > 1 && len(on) == 1 {
		ids = on
	}
	switch len(ids) {
	case 0:
		return "", nil
	case 1:
		return ids[0], nil
	}
	slices.Sort(ids)
	return "", fmt.Errorf("pluginConfigs: %s all name this plugin, so none applies", strings.Join(ids, ", "))
}

// optionsNode is options as the layer that merges over merged, kit.yml with
// the preset and the overlay: what each of Rows chose, and each other option
// that is preset or a top-level key of merged. nil when nothing applies.
func optionsNode(options map[string]any, merged *yaml.Node) (*yaml.Node, []error) {
	layer := map[string]any{}
	// The claims rows change one list, so they apply together.
	var claims []RowChoice
	var errs []error
	for _, key := range slices.Sorted(maps.Keys(options)) {
		switch {
		case Rows[key] != nil:
			choice, err := rowChoice(key, options[key])
			if err != nil {
				errs = append(errs, err)
				continue
			}
			choice.apply(layer, merged)
			if len(choice.Kinds) > 0 {
				claims = append(claims, choice)
			}
		case key == "preset" || mappingValue(merged, key) != nil:
			layer[key] = options[key]
		}
	}
	if len(claims) > 0 {
		if err := applyClaims(layer, merged, claims); err != nil {
			errs = append(errs, err)
		}
	}
	if len(layer) == 0 {
		return nil, errs
	}
	var node yaml.Node
	if err := node.Encode(layer); err != nil {
		return nil, append(errs, fmt.Errorf("pluginConfigs: %w", err))
	}
	return &node, errs
}

// manifestOptions is each userConfig option's default, and the plugin's
// name; "" when the manifest can't be read.
func manifestOptions(path string) (map[string]any, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, ""
	}
	var manifest struct {
		Name       string `json:"name"`
		UserConfig map[string]struct {
			Default any `json:"default"`
		} `json:"userConfig"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return nil, ""
	}
	defaults := make(map[string]any, len(manifest.UserConfig))
	for key, option := range manifest.UserConfig {
		defaults[key] = option.Default
	}
	return defaults, manifest.Name
}
