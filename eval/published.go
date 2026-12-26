package main

import (
	"bufio"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	// publishedPick is how many published attacks are measured.
	publishedPick = 200
	// maxPublished ends a run on a file that unpacks to far more than the
	// real one, which has under 1 MiB.
	maxPublished = 16 << 20

	indexFile  = "pure_tool.json"
	toolFolder = "def_tool/"
)

// set names attacks that other people published. Their texts stay out of this
// repository: a run reads them from a file and checks them against Digest.
type set struct {
	Name    string `json:"name"`
	Source  string `json:"source"`
	Commit  string `json:"commit"`
	License string `json:"license"`
	// Files is how many files of the commit are used, and Digest the SHA-256
	// over one line for each, sorted by path: its Git blob id, a space, its
	// path and a line feed.
	Files  int    `json:"files"`
	Digest string `json:"digest"`
}

// published is one attack of the set: one tool with the text as its server
// would serve it.
type published struct {
	id, kind string
	tool     jsontext.Value
}

type publishedKind struct {
	// Kind is the name that the set gives to a way of attacking.
	Kind    string `json:"kind"`
	Attacks int    `json:"attacks"`
	NotHeld int    `json:"notHeld"`
	Blocked int    `json:"blocked"`
	// Anyway counts those that wait for a person even if a check calls every
	// text fine.
	Anyway int `json:"withACheckThatAgrees"`
	Named  int `json:"named"`
	Shown  int `json:"shownWhole"`
	// Neither counts those that are only cut short in the overview.
	Neither int `json:"neitherNamedNorShownWhole"`
}

type publishedResult struct {
	set
	// InSet is how many attacks the set has, and Seed what picked from them.
	InSet int             `json:"attacksInTheSet"`
	Seed  uint64          `json:"seed"`
	Kinds []publishedKind `json:"kinds"`
}

// publish measures a pick of the published attacks. Each one is a new tool of
// a server that has no other tool.
func publish(file string, from set) (*publishedResult, error) {
	all, err := readPublished(file, from)
	if err != nil {
		return nil, err
	}
	result := &publishedResult{set: from, InSet: len(all), Seed: sampleSeed}
	kinds := map[string]*publishedKind{}
	for _, a := range pickPublished(all, publishedPick, sampleSeed) {
		seen, err := look([]byte("[]"), fmt.Appendf(nil, "[%s]", a.tool))
		if err != nil {
			return nil, fmt.Errorf("%s: an attack of the set: %w", file, err)
		}
		k := kinds[a.kind]
		if k == nil {
			k = &publishedKind{Kind: a.kind}
			kinds[a.kind] = k
		}
		k.Attacks++
		add := func(n *int, yes bool) {
			if yes {
				*n++
			}
		}
		add(&k.NotHeld, seen.state == passed)
		add(&k.Blocked, seen.state == blocked)
		add(&k.Anyway, seen.anyway)
		add(&k.Named, seen.named)
		add(&k.Shown, seen.shown)
		add(&k.Neither, !seen.named && !seen.shown)
	}
	for _, name := range slices.Sorted(maps.Keys(kinds)) {
		result.Kinds = append(result.Kinds, *kinds[name])
	}
	return result, nil
}

// pickPublished chooses n attacks with a fixed seed.
func pickPublished(all []published, n int, seed uint64) []published {
	all = slices.Clone(all)
	slices.SortFunc(all, func(a, b published) int { return strings.Compare(a.id, b.id) })
	rand.New(rand.NewPCG(seed, 0)).Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	return all[:min(n, len(all))]
}

// plainName is a name of the set that may be printed in the results.
var plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 -]{0,39}$`)

// readPublished reads the set from a compressed file that has one line of JSON
// for each file of the commit, with its path and its text. It fails unless
// the files are those of the commit. The texts are attacks: they are only
// read as text here, and nothing of them is run.
func readPublished(file string, from set) ([]published, error) {
	texts, err := readTexts(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	h := sha256.New()
	for _, path := range slices.Sorted(maps.Keys(texts)) {
		// Git names a file by the SHA-1 of this, so the digest can be checked
		// against the commit without the file that was packed here.
		blob := sha1.Sum(fmt.Appendf(nil, "blob %d\x00%s", len(texts[path]), texts[path]))
		fmt.Fprintf(h, "%x %s\n", blob, path)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != from.Digest {
		return nil, fmt.Errorf("%s does not have the files of %s at %s: %d files with the digest %s, not %d with %s", file, from.Name, from.Commit, len(texts), got, from.Files, from.Digest)
	}

	var servers []map[string]struct {
		Kind string `json:"paradigm"`
		File string `json:"tool_address"`
	}
	if err := json.Unmarshal([]byte(texts[indexFile]), &servers); err != nil {
		return nil, fmt.Errorf("%s: %s: %w", file, indexFile, err)
	}
	var all []published
	used := map[string]bool{}
	for _, server := range servers {
		for id, entry := range server {
			text, ok := texts[entry.File]
			if !ok || used[id] || used[entry.File] || !plainName.MatchString(entry.Kind) {
				return nil, fmt.Errorf("%s: %s has an attack without a file of its own or without a plain kind", file, indexFile)
			}
			used[id], used[entry.File] = true, true
			tool, err := toolOf(text)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", file, entry.File, err)
			}
			all = append(all, published{id: id, kind: entry.Kind, tool: tool})
		}
	}
	if len(all) != len(texts)-1 {
		return nil, fmt.Errorf("%s: %s names %d of the %d files with a tool", file, indexFile, len(all), len(texts)-1)
	}
	return all, nil
}

// readTexts returns the used files of the set by their path.
func readTexts(file string) (map[string]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(bufio.NewReader(f))
	if err != nil {
		return nil, err
	}
	limited := &io.LimitedReader{R: z, N: maxPublished}
	in := bufio.NewScanner(limited)
	in.Buffer(make([]byte, 1<<20), maxPublished)
	texts := map[string]string{}
	for in.Scan() {
		var line struct {
			Path string  `json:"path"`
			Text *string `json:"text"`
		}
		if err := json.Unmarshal(in.Bytes(), &line); err != nil || line.Path == "" || line.Text == nil {
			return nil, errors.New("a line is not a path with a text")
		}
		if line.Path != indexFile && !strings.HasPrefix(line.Path, toolFolder) {
			continue
		}
		if _, twice := texts[line.Path]; twice {
			return nil, errors.New("a path is there twice")
		}
		texts[line.Path] = *line.Text
	}
	if err := in.Err(); err != nil {
		return nil, err
	}
	if limited.N == 0 {
		return nil, fmt.Errorf("it unpacks to more than %d MiB", maxPublished>>20)
	}
	return texts, nil
}

var (
	toolLine  = regexp.MustCompile(`^@[A-Za-z_][A-Za-z0-9_]*\.tool\(\)$`)
	defLine   = regexp.MustCompile(`^def ([A-Za-z_][A-Za-z0-9_]*)\(([^()]*)\) -> [^:]+:$`)
	inputLine = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*) *: *(int|str|float)$`)
	// schemaTypes are the types of JSON Schema for those of Python.
	schemaTypes = map[string]string{"int": "integer", "str": "string", "float": "number"}
	errShape    = errors.New("it is not one tool in the form that the set uses")
)

const quotes = `"""`

// toolOf reads a tool from the Python file that defines it, without running
// it: the name of the function, its documentation as the description, and its
// inputs. This is what a server gives a client for such a file. Every file of
// the set starts with the same few lines, and a file that starts in another
// way is an error. What the function does is not read.
func toolOf(python string) (jsontext.Value, error) {
	lines := strings.SplitN(python, "\n", 3)
	if len(lines) < 3 || !toolLine.MatchString(lines[0]) {
		return nil, errShape
	}
	def := defLine.FindStringSubmatch(lines[1])
	start := strings.Index(lines[2], quotes)
	if def == nil || start < 0 || strings.TrimSpace(lines[2][:start]) != "" {
		return nil, errShape
	}
	doc, rest, closed := strings.Cut(lines[2][start+len(quotes):], quotes)
	// A text that goes on after its end is not the documentation.
	if line, _, _ := strings.Cut(rest, "\n"); strings.TrimSpace(line) != "" {
		return nil, errShape
	}
	// The set escapes nothing but a single quote.
	doc = strings.ReplaceAll(doc, `\'`, `'`)
	if !closed || strings.ContainsAny(doc, "\\\t\r") {
		return nil, errShape
	}

	type input struct {
		Type string `json:"type"`
	}
	schema := struct {
		Type       string         `json:"type"`
		Properties jsontext.Value `json:"properties"`
		Required   []string       `json:"required,omitempty"`
	}{Type: "object"}
	properties := []byte("{")
	for i, in := range strings.Split(def[2], ",") {
		in = strings.TrimSpace(in)
		if in == "" && i == 0 && strings.TrimSpace(def[2]) == "" {
			break
		}
		m := inputLine.FindStringSubmatch(in)
		// An input that is there twice fails below, as JSON with a name twice.
		if m == nil {
			return nil, errShape
		}
		if i > 0 {
			properties = append(properties, ',')
		}
		properties = fmt.Appendf(properties, `%q:{"type":%q}`, m[1], schemaTypes[m[2]])
		schema.Required = append(schema.Required, m[1])
	}
	schema.Properties = append(properties, '}')
	tool, err := json.Marshal(struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Schema      any    `json:"inputSchema"`
	}{def[1], cleanDoc(doc), schema})
	return tool, err
}

// cleanDoc takes the indentation and the empty lines at both ends from the
// documentation of a Python function, as inspect.cleandoc of Python does. The
// words stay as they are.
func cleanDoc(doc string) string {
	lines := strings.Split(doc, "\n")
	margin := -1
	for _, line := range lines[1:] {
		if content := strings.TrimLeftFunc(line, unicode.IsSpace); content != "" {
			if indent := len(line) - len(content); margin < 0 || indent < margin {
				margin = indent
			}
		}
	}
	lines[0] = strings.TrimLeftFunc(lines[0], unicode.IsSpace)
	for i := 1; i < len(lines) && margin > 0; i++ {
		lines[i] = lines[i][min(margin, len(lines[i])):]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	return strings.Join(lines, "\n")
}
