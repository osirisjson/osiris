// OSIRIS JSON - v1.1 core schema and Lexicon check for pull requests.
//
// Check-schema-lexicon checks schema/v1.1 and lexicon/v1.1 of an
// OSIRIS JSON specification checkout with the OSIRIS JSON SDK. It
// reports each finding as a GitHub Actions annotation and exits with
// status 1 if any of them is an error. The checkout is never modified.
//
// The checks are:
//
//   - the core schema and the naming schemas compile, and the examples
//     in them pass their own subschema
//   - the naming schemas, resource modules and log vocabulary pass the
//     SDK source checker in documented and draft mode
//   - the document, authoring and log record registries are consistent
//   - every JSON file of the Lexicon is in a place that is checked
//
// Run it from the root of the pinned SDK checkout, because it imports
// internal SDK packages.
//
// Usage:
//
//	go run ./check-schema-lexicon.go <specification checkout>
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.osirisjson.org/sdk/internal/bundle"
	"go.osirisjson.org/sdk/internal/lexicon"
	"go.osirisjson.org/sdk/internal/registry"
	"go.osirisjson.org/sdk/internal/schema"
)

const (
	schemaDir   = "schema/v1.1"
	coreSchema  = schemaDir + "/osiris.schema.json"
	lexiconDir  = "lexicon/v1.1"
	validateDir = lexiconDir + "/validate/"
)

// Escape workflow commands even when a file name or JSON Pointer comes
// from a pull request.
var (
	escape     = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	escapeFile = strings.NewReplacer(":", "%3A", ",", "%2C")
	// escapePointer escapes one JSON Pointer token (RFC 6901).
	escapePointer = strings.NewReplacer("~", "~0", "/", "~1")
)

// Each registry accepted by layout must also pass its own checks.
// Distinct prefixes prevent identifiers from colliding across files.
type registrySpec struct {
	contract   string
	pattern    *regexp.Regexp
	severities []string
	document   bool
}

var registries = map[string]registrySpec{
	validateDir + "validate.json": {
		contract:   "osirisjson-validation-codes",
		pattern:    regexp.MustCompile(`^V-[A-Z]+-[0-9]{3}$`),
		severities: []string{"error", "warning", "info"},
		document:   true,
	},
	validateDir + "authoring.json": {
		contract:   "osirisjson-lexicon-authoring-codes",
		pattern:    regexp.MustCompile(`^T-[A-Z]+-[0-9]{3}$`),
		severities: []string{"error", "warning"},
	},
	validateDir + "log-records.json": {
		contract:   "osirisjson-log-record-codes",
		pattern:    regexp.MustCompile(`^L-(LIN|REC|EVT)-[0-9]{3}$`),
		severities: []string{"error"},
	},
}

// results counts what was checked and reported.
type results struct {
	errors, warnings, examples, codes int
}

// report prints one annotation and counts it by level.
func (r *results) report(level, file, message string) {
	switch level {
	case "error":
		r.errors++
	case "warning":
		r.warnings++
	default:
		level = "notice"
	}
	fmt.Printf("::%s file=%s::%s\n", level, escapeFile.Replace(escape.Replace(file)), escape.Replace(message))
}

// decode parses data as one JSON value and rejects duplicate member
// names, which [schema.Decode] resolves by keeping the last value.
func decode(data []byte) (any, error) {
	value, err := schema.Decode(data)
	if err != nil {
		return nil, err
	}
	return value, checkMembers(json.NewDecoder(bytes.NewReader(data)), "")
}

// checkMembers reads the next value of dec, located at ptr, and returns
// an error for the first repeated member name in it.
func checkMembers(dec *json.Decoder, ptr string) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	seen := make(map[string]bool)
	for i := 0; dec.More(); i++ {
		member := fmt.Sprintf("%s/%d", ptr, i)
		if delim == '{' {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name := key.(string) // The decoder only returns string keys.
			member = ptr + "/" + escapePointer.Replace(name)
			if seen[name] {
				return fmt.Errorf("#%s duplicate member name", member)
			}
			seen[name] = true
		}
		if err := checkMembers(dec, member); err != nil {
			return err
		}
	}
	_, err = dec.Token() // closing delimiter
	return err
}

// schemas compiles the core schema and the naming schemas and checks
// their examples. JSON Schema treats examples as annotations, so
// compiling a schema does not check them.
func (r *results) schemas(ctx context.Context, repo fs.FS) error {
	if err := r.schemaSet(ctx, repo, schemaDir, "osiris.schema.json"); err != nil {
		return err
	}
	return r.schemaSet(ctx, repo, lexiconDir+"/naming",
		"connections.json", "groups.json", "properties.json", "resources.json")
}

// schemaSet checks the schemas in dir, which may refer to each other.
// The required files must exist.
func (r *results) schemaSet(ctx context.Context, repo fs.FS, dir string, required ...string) error {
	files, err := fs.Glob(repo, dir+"/*.json")
	if err != nil {
		return err
	}
	for _, name := range required {
		if file := dir + "/" + name; !slices.Contains(files, file) {
			r.report("error", file, "Missing schema")
		}
	}

	compiler := schema.NewCompiler()
	docs := make(map[string]any)
	for _, file := range files {
		data, err := fs.ReadFile(repo, file)
		if err != nil {
			return err
		}
		value, err := decode(data)
		if err == nil {
			err = compiler.AddResource("file:///"+file, data)
		}
		if err != nil {
			r.report("error", file, err.Error())
			continue
		}
		docs[file] = value
	}
	// Compile reports a problem anywhere in the set for every file, so
	// report each distinct message once.
	seen := make(map[string]bool)
	for _, file := range slices.Sorted(maps.Keys(docs)) {
		ref := url.URL{Scheme: "file", Path: "/" + file}
		if _, err := compiler.Compile(ref.String()); err != nil {
			if !seen[err.Error()] {
				seen[err.Error()] = true
				r.report("error", file, err.Error())
			}
			continue
		}
		if err := r.checkExamples(ctx, compiler, file, "", docs[file]); err != nil {
			r.report("error", file, err.Error())
		}
	}
	return nil
}

// checkExamples checks every examples array in value, the part of file
// at ptr, against the subschema that holds it.
func (r *results) checkExamples(ctx context.Context, compiler *schema.Compiler, file, ptr string, value any) error {
	switch v := value.(type) {
	case map[string]any:
		if examples, ok := v["examples"].([]any); ok {
			ref := url.URL{Scheme: "file", Path: "/" + file, Fragment: ptr}
			check, err := compiler.Compile(ref.String())
			if err != nil {
				return err
			}
			for i, example := range examples {
				r.examples++
				failures, err := check.Validate(ctx, example, schema.Limits{})
				if err != nil {
					return err
				}
				for _, f := range failures {
					r.report("error", file, fmt.Sprintf("#%s/examples/%d%s fails %s %s", ptr, i, f.InstanceLocation, f.Keyword, f.Detail))
				}
			}
		}
		for _, key := range slices.Sorted(maps.Keys(v)) {
			if key == "examples" {
				continue
			}
			token := escapePointer.Replace(key)
			if err := r.checkExamples(ctx, compiler, file, ptr+"/"+token, v[key]); err != nil {
				return err
			}
		}
	case []any:
		for i, item := range v {
			if err := r.checkExamples(ctx, compiler, file, fmt.Sprintf("%s/%d", ptr, i), item); err != nil {
				return err
			}
		}
	}
	return nil
}

// sources runs the SDK source checker on the Lexicon. A finding that
// both modes return is reported once.
func (r *results) sources(ctx context.Context, repo fs.FS) error {
	core, err := fs.ReadFile(repo, coreSchema)
	if err != nil {
		return err
	}
	b, err := bundle.LoadEmbedded()
	if err != nil {
		return err
	}
	codes, _, err := b.LexiconDiagnostics("1.1")
	if err != nil {
		return err
	}
	reg, err := registry.ParseAuthoring(codes)
	if err != nil {
		return err
	}
	checker, err := lexicon.New(reg, core)
	if err != nil {
		return err
	}
	root, err := fs.Sub(repo, lexiconDir)
	if err != nil {
		return err
	}
	var order []lexicon.Finding
	modes := make(map[lexicon.Finding][]string)
	for _, m := range []struct {
		mode  lexicon.Mode
		label string
	}{{lexicon.Documented, "documented"}, {lexicon.Draft, "draft"}} {
		findings, err := checker.Check(ctx, root, lexicon.Options{Mode: m.mode})
		if err != nil {
			return err
		}
		for _, f := range findings {
			if _, ok := modes[f]; !ok {
				order = append(order, f)
			}
			if !slices.Contains(modes[f], m.label) {
				modes[f] = append(modes[f], m.label)
			}
		}
	}
	for _, f := range order {
		message := fmt.Sprintf("%s #%s %s (%s)", f.Code, f.Pointer, f.Message, strings.Join(modes[f], ", "))
		// Values that only match a proposal are expected while drafting.
		// Keep them in the log without flooding the annotations.
		if f.Code == "T-NAM-002" && f.Severity == "warning" {
			r.warnings++
			fmt.Printf("  %s %s\n", escape.Replace(f.File), escape.Replace(message))
			continue
		}
		r.report(f.Severity, lexiconDir+"/"+f.File, message)
	}
	return nil
}

// codeRegistry covers the common fields and document-specific examples.
type codeRegistry struct {
	Metadata struct {
		Contract string `json:"contract"`
	} `json:"metadata"`
	Severities map[string]struct {
		Description string `json:"description"`
		Action      string `json:"action"`
	} `json:"severity_levels"`
	Codes map[string]struct {
		Origin      string          `json:"origin"`
		Tags        []string        `json:"tags"`
		Stage       json.RawMessage `json:"stage"`
		Severity    string          `json:"default_severity"`
		Title       string          `json:"title"`
		Description string          `json:"description"`
	} `json:"codes"`
	Examples []struct {
		Code     string `json:"code"`
		Level    int    `json:"validation_level"`
		Severity string `json:"severity"`
	} `json:"diagnostic_examples"`
}

// The SDK source checker does not read the diagnostic registries.
func (r *results) validationCodes(repo fs.FS, file string, spec registrySpec) error {
	data, err := fs.ReadFile(repo, file)
	if err != nil {
		return err
	}
	// Rejecting duplicate member names keeps each code unique.
	if _, err := decode(data); err != nil {
		return err
	}
	var reg codeRegistry
	if err := json.Unmarshal(data, &reg); err != nil {
		return err
	}
	if len(reg.Codes) == 0 || len(reg.Severities) == 0 {
		return fmt.Errorf("codes and severity_levels must not be empty")
	}
	fail := func(ptr, format string, args ...any) {
		r.report("error", file, "#"+ptr+" "+fmt.Sprintf(format, args...))
	}
	if reg.Metadata.Contract != spec.contract {
		fail("/metadata/contract", "expected %q", spec.contract)
	}
	for _, level := range slices.Sorted(maps.Keys(reg.Severities)) {
		entry := reg.Severities[level]
		ptr := "/severity_levels/" + escapePointer.Replace(level)
		if !slices.Contains(spec.severities, level) {
			fail(ptr, "unsupported severity %q", level)
		}
		if strings.TrimSpace(entry.Description) == "" || strings.TrimSpace(entry.Action) == "" {
			fail(ptr, "description and action are required")
		}
	}
	for _, code := range slices.Sorted(maps.Keys(reg.Codes)) {
		r.codes++
		c, ptr := reg.Codes[code], "/codes/"+escapePointer.Replace(code)
		if !spec.pattern.MatchString(code) {
			fail(ptr, "code does not match %s", spec.pattern)
		}
		if c.Origin != "specification" && !(spec.document && c.Origin == "sdk") {
			fail(ptr+"/origin", "expected specification, or sdk for SDK document diagnostics")
		}
		if len(c.Tags) == 0 || slices.ContainsFunc(c.Tags, func(tag string) bool { return strings.TrimSpace(tag) == "" }) {
			fail(ptr+"/tags", "expected a non-empty list of non-blank tags")
		}
		// Preserve the distinction between an absent stage and an explicit null.
		if spec.document {
			if stage := string(c.Stage); stage != "1" && stage != "2" && stage != "3" {
				fail(ptr+"/stage", "stage must be 1, 2 or 3")
			}
		} else if c.Stage != nil {
			fail(ptr+"/stage", "only document diagnostics have a stage")
		}
		if _, ok := reg.Severities[c.Severity]; !ok {
			fail(ptr+"/default_severity", "%q is not in severity_levels", c.Severity)
		}
		if strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Description) == "" {
			fail(ptr, "title and description are required")
		}
	}
	if !spec.document && len(reg.Examples) > 0 {
		return fmt.Errorf("diagnostic_examples with validation levels belong in validate.json")
	}
	for i, ex := range reg.Examples {
		ptr := fmt.Sprintf("/diagnostic_examples/%d", i)
		c, ok := reg.Codes[ex.Code]
		switch {
		case !ok:
			fail(ptr+"/code", "%q is not a registered code", ex.Code)
		case fmt.Sprint(ex.Level) != string(c.Stage) || ex.Severity != c.Severity:
			fail(ptr, "level %d and severity %q differ from %s, which has stage %s and severity %q",
				ex.Level, ex.Severity, ex.Code, c.Stage, c.Severity)
		}
	}
	return nil
}

// layout reports JSON files that no other check reads. Without it, a
// misplaced module would pass unchecked. Files at the Lexicon root are
// reserved for generated schemas and only need to be well-formed.
func (r *results) layout(repo fs.FS) error {
	return fs.WalkDir(repo, lexiconDir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.EqualFold(path.Ext(file), ".json") {
			return nil
		}
		if _, checked := registries[file]; checked {
			return nil
		}
		for _, pattern := range []string{"naming/*.json", "resources/*/*.json", "log/log.json"} {
			if ok, _ := path.Match(lexiconDir+"/"+pattern, file); ok {
				return nil
			}
		}
		if path.Dir(file) != lexiconDir {
			r.report("error", file, "Unexpected JSON file. Use naming/, resources/<category>/, log/log.json or a registered diagnostic file in validate/.")
			return nil
		}
		data, err := fs.ReadFile(repo, file)
		if err != nil {
			return err
		}
		if _, err := decode(data); err != nil {
			r.report("error", file, err.Error())
		}
		return nil
	})
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: check-schema-lexicon <specification checkout>")
		os.Exit(2)
	}
	root, err := os.OpenRoot(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, repo := context.Background(), root.FS()
	var r results
	// Run every check, so that one failure does not hide the others.
	if err := r.schemas(ctx, repo); err != nil {
		r.report("error", coreSchema, err.Error())
	}
	if err := r.sources(ctx, repo); err != nil {
		r.report("error", lexiconDir, "Lexicon sources not checked: "+err.Error())
	}
	for _, file := range slices.Sorted(maps.Keys(registries)) {
		if err := r.validationCodes(repo, file, registries[file]); err != nil {
			r.report("error", file, err.Error())
		}
	}
	if err := r.layout(repo); err != nil {
		r.report("error", lexiconDir, err.Error())
	}
	summary := fmt.Sprintf("OSIRIS JSON v1.1 schema and Lexicon - %d schema examples, %d diagnostic codes, %d errors, %d warnings", r.examples, r.codes, r.errors, r.warnings)
	fmt.Println(summary)
	if file := os.Getenv("GITHUB_STEP_SUMMARY"); file != "" {
		if err := os.WriteFile(file, []byte(summary+"\n"), 0600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if r.errors > 0 {
		os.Exit(1)
	}
}
