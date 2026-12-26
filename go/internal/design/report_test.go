package design

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// report runs Tokens on a repo holding files, and returns its rows without
// the header, and stderr.
func report(t *testing.T, files map[string]string) (rows []string, stderr string) {
	t.Helper()
	root := t.TempDir()
	testutil.Git(t, root, "init", "-q")
	for name, body := range files {
		testutil.Write(t, filepath.Join(root, name), body)
	}
	var out, errs bytes.Buffer
	if status := Tokens([]string{root}, "", []string{"vendor"}, []string{"deps.lock"}, &out, &errs); status != 0 {
		t.Fatalf("status %d: %s", status, errs.String())
	}
	header, body, _ := strings.Cut(out.String(), "\n")
	if header != "kind\ttoken\tvalue\ttheme\twhere\tuses\tsee" {
		t.Fatalf("header %q", header)
	}
	if body == "" {
		return nil, errs.String()
	}
	return strings.Split(strings.TrimSuffix(body, "\n"), "\n"), errs.String()
}

const themeCSS = `@import "tailwindcss";
@theme {
  --color-brand: oklch(0.7 0.1 190); /* --color-legacy goes away */
  --color-ink: #1A1A1A;
  --color-text: rgb(26 26 26);
  --color-legacy: #f80;
  --radius-card: 24px;
  --spacing-gone: 3px;
}
:root { --surface: #fff; --card: var(--surface); }
.dark { --surface: #000; }
.panel {
  color: var(--color-ink);
  background: url(data:image/png;base64,aaaa) var(--card);
  border-color: var(--color-outline);
  outline-color: var(--ring, red);
  border-radius: 1.5rem;
  width: 24px;
  --local: 24px;
}
`

func TestTokensReport(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"one theme and its users", map[string]string{
			"web/theme.css": themeCSS,
			"web/Badge.tsx": "export const Badge = ({ tone }) => (\n  <i className={`text-${tone} rounded-card hover:bg-brand/50 bg-nope-500`} style={{ color: \"#43b2ac\" }} />\n);\n",
			"docs/notes.md": "Use `text-text`, never #1a1a1a or var(--made-up).\n",
			"vendor/x.css":  ":root { --vendored: 1px; }\n",
		}, []string{
			"token\t--color-brand\toklch(0.7 0.1 190)\t@theme\tweb/theme.css:3\t1\t",
			"token\t--color-ink\t#1A1A1A\t@theme\tweb/theme.css:4\t1\t",
			"token\t--color-text\trgb(26 26 26)\t@theme\tweb/theme.css:5\t1\t",
			"token\t--color-legacy\t#f80\t@theme\tweb/theme.css:6\t?\tweb/Badge.tsx:2 text-",
			"token\t--radius-card\t24px\t@theme\tweb/theme.css:7\t1\t",
			"token\t--spacing-gone\t3px\t@theme\tweb/theme.css:8\t0\t",
			"token\t--surface\t#fff\t:root\tweb/theme.css:10\t1\t",
			"token\t--card\tvar(--surface)\t:root\tweb/theme.css:10\t1\t",
			"token\t--surface\t#000\t.dark\tweb/theme.css:11\t1\t",
			"token\t--local\t24px\t.panel\tweb/theme.css:19\t0\t",
			"duplicate\t--color-text\trgb(26 26 26)\t@theme\tweb/theme.css:5\t\t--color-ink",
			"undefined\t--color-nope-500\t\t\tweb/Badge.tsx:2\t1\tnothing like it is defined, so a dependency may set it",
			"undefined\t--color-outline\t\t\tweb/theme.css:15\t1\t",
			"undefined\t--ring\tfallback\t\tweb/theme.css:16\t1\tnothing like it is defined, so a dependency may set it",
			"hard-coded\t\t#43b2ac\t\tweb/Badge.tsx:2\t\t--color-brand",
			"hard-coded\t\tborder-radius: 1.5rem\t\tweb/theme.css:17\t\t--radius-card",
		}},
		{"names equal in one theme and not in the other aren't duplicates", map[string]string{
			"a.css": ":root { --a: #fff; --b: white; --c: #ffffff; --d: #fff; }\n.dark { --a: #000; --c: #111; --d: #000 }\n",
		}, []string{
			"token\t--a\t#fff\t:root\ta.css:1\t0\t",
			"token\t--b\twhite\t:root\ta.css:1\t0\t",
			"token\t--c\t#ffffff\t:root\ta.css:1\t0\t",
			"token\t--d\t#fff\t:root\ta.css:1\t0\t",
			"token\t--a\t#000\t.dark\ta.css:2\t0\t",
			"token\t--c\t#111\t.dark\ta.css:2\t0\t",
			"token\t--d\t#000\t.dark\ta.css:2\t0\t",
			"duplicate\t--d\t#fff\t:root\ta.css:1\t\t--a",
		}},
		{"a design tokens file", map[string]string{
			"base.tokens.json": `{
  "color": {
    "$type": "color",
    "ink": { "$value": { "colorSpace": "srgb", "components": [1, 0, 0], "alpha": 0.5 } },
    "text": { "$value": "{color.ink}" },
    "old": { "value": "#ff000080", "$extensions": { "x": { "value": "#123456" } } }
  },
  "space": { "md": { "$value": { "value": 16, "unit": "px" } } }
}
`,
			"app.scss": ".a {\n  // color: #ff000080;\n  .b { color: var(--color-text); padding: 1rem 0; }\n}\n",
		}, []string{
			"token\tcolor.ink\trgb(100% 0% 0% / 0.5)\t\tbase.tokens.json:4\t1\t",
			"token\tcolor.text\t{color.ink}\t\tbase.tokens.json:5\t1\t",
			"token\tcolor.old\t#ff000080\t\tbase.tokens.json:6\t0\t",
			"token\tspace.md\t16px\t\tbase.tokens.json:8\t0\t",
			"duplicate\tcolor.old\t#ff000080\t\tbase.tokens.json:6\t\tcolor.ink",
			"hard-coded\t\tpadding: 1rem\t\tapp.scss:3\t\tspace.md",
		}},
		{"a style block, an arbitrary class, and a template", map[string]string{
			"Card.vue":        "<template>\n  <p class=\"p-[24px] shadow-[0_1px_2px_#000] m-[7px]\">\n</template>\n<style>\n:root { --pad: 24px; --lift: 0 1px 2px black; --shade: 0 1px 2px rgb(0, 0, 0); }\n</style>\n",
			"home.blade.php":  "<p style=\"gap: var(--pad)\">{{ \"var(--lift)\" }}</p>\n",
			"Card.stories.ts": "export const A = { c: \"var(--shade)\", pad: \"p-[24px]\" };\n",
		}, []string{
			"token\t--pad\t24px\t:root\tCard.vue:5\t1\t",
			"token\t--lift\t0 1px 2px black\t:root\tCard.vue:5\t1\t",
			"token\t--shade\t0 1px 2px rgb(0, 0, 0)\t:root\tCard.vue:5\t1\t",
			"hard-coded\t\tp-[24px]\t\tCard.vue:2\t\t--pad",
			"hard-coded\t\tshadow-[0_1px_2px_#000]\t\tCard.vue:2\t\t--shade",
		}},
		{"what only code defines isn't undefined", map[string]string{
			"font.ts": "Inter({ variable: \"--font-inter\" }); el.style.setProperty(\"--x\", 1);\n",
			"a.css":   "@property --angle { syntax: \"<angle>\"; }\n.a { font: var(--font-inter); x: var(--x) var(--angle); }\n",
		}, nil},
		{"Tailwind reads some theme variables itself", map[string]string{
			"a.css": "@import 'tailwindcss';\n@theme inline { --spacing: 4px; --default-font-family: X; --breakpoint-tab: 40rem; --color-*: initial; --text-lg--line-height: 2; --radius: 9px; --z-index-top: 9 }\n",
			"a.tsx": "<p className=\"tab:flex text-lg -m-1 rounded\" style={{ c: \"var(--color-red-500)\" }} />\n",
		}, []string{
			"token\t--spacing\t4px\t@theme inline\ta.css:2\t?\tread by Tailwind",
			"token\t--default-font-family\tX\t@theme inline\ta.css:2\t?\tread by Tailwind",
			"token\t--breakpoint-tab\t40rem\t@theme inline\ta.css:2\t1\t",
			"token\t--text-lg--line-height\t2\t@theme inline\ta.css:2\t1\t",
			"token\t--radius\t9px\t@theme inline\ta.css:2\t1\t",
			"token\t--z-index-top\t9\t@theme inline\ta.css:2\t?\tno class is documented for its namespace",
		}},
		{"a length is compared only with a token for its purpose", map[string]string{
			"a.css": ":root { --space-4: 1rem; --radius-lg: 1rem; --text-base: 1rem; --text-sm--line-height: 1rem; --z: 1rem; }\n.a { padding: 1rem; font-size: 16px; border-top-left-radius: 16px; width: 16px; }\n",
			"a.tsx": "<p className=\"w-[16px] rounded-t-[16px]\" />\n",
		}, []string{
			"token\t--space-4\t1rem\t:root\ta.css:1\t0\t",
			"token\t--radius-lg\t1rem\t:root\ta.css:1\t0\t",
			"token\t--text-base\t1rem\t:root\ta.css:1\t0\t",
			"token\t--text-sm--line-height\t1rem\t:root\ta.css:1\t0\t",
			"token\t--z\t1rem\t:root\ta.css:1\t0\t",
			"hard-coded\t\tpadding: 1rem\t\ta.css:2\t\t--space-4, --z",
			"hard-coded\t\tfont-size: 16px\t\ta.css:2\t\t--text-base, --text-sm--line-height, --z",
			"hard-coded\t\tborder-top-left-radius: 16px\t\ta.css:2\t\t--radius-lg, --z",
			"hard-coded\t\tw-[16px]\t\ta.tsx:1\t\t--space-4, --z",
			"hard-coded\t\trounded-t-[16px]\t\ta.tsx:1\t\t--radius-lg, --z",
		}},
		{"a brace or a comment mark in a string opens nothing", map[string]string{
			"a.css":  ".x::before { content: \"{\"; quotes: '\\'}' \"/*\"; }\n@theme { --color-brand: #112233; }\n.y { content: \"*/;\"; }\n",
			"a.tsx":  "<p className=\"bg-brand\" />\n",
			"b.scss": "// it's \"\n.z { content: \" // \"; }\n:root { --b: 1px; }\n",
		}, []string{
			"token\t--color-brand\t#112233\t@theme\ta.css:2\t1\t",
			"token\t--b\t1px\t:root\tb.scss:3\t0\t",
		}},
		{"a wholly built name may be any custom property", map[string]string{
			"a.css": ":root { --dyn: #112233; }\n",
			"a.tsx": "const s = { color: `var(--${name})` };\n",
		}, []string{"token\t--dyn\t#112233\t:root\ta.css:1\t?\ta.tsx:1 --"}},
		{"a name built in Sass, by a +, or in a script", map[string]string{
			"a.scss": ":root { --gap-a: 1px; --pad-a: 1px; --rim-a: 1px; --tone-a: red; }\n@each $s in $all { .b { gap: var(--gap-#{$s}); } }\n",
			"a.tsx":  "<p className={`bg-(--tone-${tone})`} />\n",
			"a.ts":   "const pad = \"var(--pad-\" + size + \")\"; root.getPropertyValue('--rim-' + size);\n",
		}, []string{
			"token\t--gap-a\t1px\t:root\ta.scss:1\t?\ta.scss:2 --gap-",
			"token\t--pad-a\t1px\t:root\ta.scss:1\t?\ta.ts:1 --pad-",
			"token\t--rim-a\t1px\t:root\ta.scss:1\t?\ta.ts:1 --rim-",
			"token\t--tone-a\tred\t:root\ta.scss:1\t?\ta.tsx:1 --tone-",
		}},
		{"a built flag or a built name being set reads no token", map[string]string{
			"a.css":  ":root { --dead: #112233; }\n",
			"a.tsx":  "<p style={{ [`--${name}`]: 1 }} ref={(e) => e.style.setProperty(`--${name}`, 1)} />;\n",
			"run.ts": "exec(`tool --${flag}`);\n",
			"b.scss": ".b { &--#{$mod} { gap: 1px; } }\n",
		}, []string{"token\t--dead\t#112233\t:root\ta.css:1\t0\t"}},
		{"Tailwind's base styles read the sans and mono fonts", map[string]string{
			"a.css": "@import \"tailwindcss\";\n@theme { --font-sans: Geist; --font-mono--font-feature-settings: \"zero\"; --font-serif: Lora; --font-sansation: X; }\n",
		}, []string{
			"token\t--font-sans\tGeist\t@theme\ta.css:2\t?\tread by Tailwind",
			"token\t--font-mono--font-feature-settings\t\"zero\"\t@theme\ta.css:2\t?\tread by Tailwind",
			"token\t--font-serif\tLora\t@theme\ta.css:2\t0\t",
			"token\t--font-sansation\tX\t@theme\ta.css:2\t0\t",
		}},
		{"a tokens file's own keys and descriptions use nothing", map[string]string{
			"a.tokens.json": `{ "gone": { "$value": "#777777", "$description": "The gone ink: \"old\"." }, "ink": { "$value": "#111111" },
  "text": { "$value": "{ink}", "$extensions": { "dark": "{pale}" } }, "pale": { "$value": "#eeeeee" } }`,
		}, []string{
			"token\tgone\t#777777\t\ta.tokens.json:1\t0\t",
			"token\tink\t#111111\t\ta.tokens.json:1\t1\t",
			"token\ttext\t{ink}\t\ta.tokens.json:2\t0\t",
			"token\tpale\t#eeeeee\t\ta.tokens.json:2\t1\t",
		}},
		{"a camelCase token's custom property is defined, with a build's prefix or without", map[string]string{
			"a.css":         ".a { font-size: var(--font-size-body-large); gap: var(--acme-font-size-body-large); top: var(--font-size-none); }\n",
			"a.tokens.json": `{ "fontSize": { "bodyLarge": { "$value": "18px" } } }`,
		}, []string{
			"token\tfontSize.bodyLarge\t18px\t\ta.tokens.json:1\t2\t",
			"undefined\t--font-size-none\t\t\ta.css:1\t1\t",
		}},
		{"a color inside a function is written out, but not one in a url() or a var() fallback", map[string]string{
			"a.css": ":root { --grad: #abcdef; --deep: rgb(1 2 3); }\n.h { background: linear-gradient(#abcdef, #fff, #abcdef); color: color-mix(in srgb, rgb(from #abcdef r g b) 50%, rgb(1, 2, 3)); }\n.i { fill: url(#abcdef); color: var(--grad, #abcdef); background: image-set(url(#abcdef)) var(--deep, rgb(1 2 3)); content: \"(#abcdef)\"; }\n",
			"a.tsx": "<p className=\"bg-[linear-gradient(90deg,#abcdef_10%,white)]\" />\n",
		}, []string{
			"token\t--grad\t#abcdef\t:root\ta.css:1\t1\t",
			"token\t--deep\trgb(1 2 3)\t:root\ta.css:1\t1\t",
			"hard-coded\t\tbackground: #abcdef\t\ta.css:2\t\t--grad",
			"hard-coded\t\tcolor: #abcdef\t\ta.css:2\t\t--grad",
			"hard-coded\t\tcolor: rgb(1, 2, 3)\t\ta.css:2\t\t--deep",
			"hard-coded\t\tbg-[linear-gradient(90deg,#abcdef_10%,white)]\t\ta.tsx:1\t\t--grad",
		}},
		{"a type hint isn't part of a class's value", map[string]string{
			"a.css": "@theme { --color-ink: #1a1a1a; --text-body: 18px; --spacing-lg: 24px; }\n",
			"a.tsx": "<p className=\"text-[color:#1a1a1a] text-[length:18px] bg-[#1a1a1a] bg-[length:24px] bg-[url(https://x.io/18px)]\" />\n",
		}, []string{
			"token\t--color-ink\t#1a1a1a\t@theme\ta.css:1\t0\t",
			"token\t--text-body\t18px\t@theme\ta.css:1\t0\t",
			"token\t--spacing-lg\t24px\t@theme\ta.css:1\t0\t",
			"hard-coded\t\ttext-[color:#1a1a1a]\t\ta.tsx:1\t\t--color-ink",
			"hard-coded\t\ttext-[length:18px]\t\ta.tsx:1\t\t--text-body",
			"hard-coded\t\tbg-[#1a1a1a]\t\ta.tsx:1\t\t--color-ink",
		}},
		{"no tokens", map[string]string{"main.go": "package main\n"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, stderr := report(t, tc.files)
			if !slices.Equal(got, tc.want) || stderr != "" {
				t.Errorf("got\n%s\nwant\n%s\nstderr %q", strings.Join(got, "\n"), strings.Join(tc.want, "\n"), stderr)
			}
		})
	}
}

func TestTokensNamesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	_, stderr := report(t, map[string]string{"a.sass": ":root\n  --gap: 1px\n", "b.tokens.json": "{ \"a\": "})
	for _, want := range []string{"a.sass", "b.tokens.json"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %s", want, stderr)
		}
	}
	var out bytes.Buffer
	if status := Tokens([]string{"a", "b"}, "", nil, nil, &out, &out); status != 2 {
		t.Errorf("two roots: status %d, want 2", status)
	}
	if status := Tokens(nil, t.TempDir(), nil, nil, &out, &out); status != 1 {
		t.Errorf("a root git can't list: status %d, want 1", status)
	}
}
