package cmdutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/itchyny/gojq"
	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

// JSONFlag accepts --json with an optional comma-separated field list.
type JSONFlag struct {
	Enabled bool
	Fields  []string
}

// String implements pflag.Value.
func (j *JSONFlag) String() string {
	if !j.Enabled {
		return ""
	}
	if len(j.Fields) == 0 {
		return "all"
	}
	return strings.Join(j.Fields, ",")
}

// Set implements pflag.Value.
func (j *JSONFlag) Set(value string) error {
	j.Enabled = true
	j.Fields = nil
	if value == "" || value == "all" {
		return nil
	}
	for _, field := range strings.Split(value, ",") {
		field = strings.TrimSpace(field)
		if field != "" {
			j.Fields = append(j.Fields, field)
		}
	}
	return nil
}

// Type implements pflag.Value.
func (j *JSONFlag) Type() string { return "fields" }

// OutputFlags controls structured output for a command.
type OutputFlags struct {
	JSON     JSONFlag
	Template string
	JQ       string

	// knownFields, when set, is used to validate --json fields and document
	// them in the flag help even when the result is an empty list.
	knownFields []string
}

// AddOutputFlags registers --json, --template, and --jq on cmd. Optional
// fields are advertised in the --json help text.
func AddOutputFlags(cmd *cobra.Command, fields ...string) *OutputFlags {
	o := &OutputFlags{knownFields: fields}
	usage := "Output JSON; use --json=FIELD,... to select fields"
	if len(fields) > 0 {
		usage += " (fields: " + strings.Join(fields, ", ") + ")"
	}
	cmd.Flags().Var(&o.JSON, "json", usage)
	if flag := cmd.Flags().Lookup("json"); flag != nil {
		flag.NoOptDefVal = "all"
	}
	cmd.Flags().StringVar(&o.Template, "template", "", "Format output with a Go template")
	cmd.Flags().StringVar(&o.JQ, "jq", "", "Filter JSON output with a jq expression")
	return o
}

// IsJSON reports whether JSON output was requested.
func (o *OutputFlags) IsJSON() bool {
	return o.JSON.Enabled || o.JQ != "" || o.Template != ""
}

// JSONFields derives the top-level JSON field names of v's struct type.
func JSONFields(v any) []string {
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	var fields []string
	collectJSONFields(t, &fields)
	return fields
}

func collectJSONFields(t reflect.Type, out *[]string) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if field.Anonymous && name == "" {
			embedded := field.Type
			for embedded.Kind() == reflect.Pointer {
				embedded = embedded.Elem()
			}
			if embedded.Kind() == reflect.Struct {
				collectJSONFields(embedded, out)
				continue
			}
		}
		if !field.IsExported() {
			continue
		}
		if name == "" {
			name = field.Name
		}
		*out = append(*out, name)
	}
}

// Print writes v as JSON, a Go template, or a jq expression.
func (o *OutputFlags) Print(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if o.JQ != "" && o.Template != "" {
		return fmt.Errorf("--jq and --template cannot be used together")
	}
	if len(o.JSON.Fields) > 0 {
		// Field selection also works as a pre-filter for templates and jq.
		data, err = o.filterJSON(data)
		if err != nil {
			return err
		}
	}
	if o.JQ != "" {
		return runJQ(w, o.JQ, data)
	}
	if o.Template != "" {
		return runTemplate(w, o.Template, data)
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, buf.String())
	return err
}

// filterJSON validates and filters raw JSON according to --json=FIELD,...
// Field paths may be nested with dots (for example author.display_name).
func (o *OutputFlags) filterJSON(raw []byte) ([]byte, error) {
	fields := o.JSON.Fields
	nodes, err := buildFieldTree(fields)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, field := range o.knownFields {
		known[field] = true
	}
	if len(o.knownFields) > 0 {
		for _, node := range nodes {
			if !known[node.name] {
				return nil, fmt.Errorf("invalid field %q; available fields: %s", node.name, strings.Join(o.knownFields, ", "))
			}
		}
	}
	filtered, err := filterRawJSON(raw, nodes, "", known)
	if err != nil {
		return nil, err
	}
	return filtered, nil
}

type fieldNode struct {
	name     string
	children []*fieldNode
}

func buildFieldTree(fields []string) ([]*fieldNode, error) {
	var roots []*fieldNode
	for _, spec := range fields {
		parts := strings.Split(spec, ".")
		for _, part := range parts {
			if strings.TrimSpace(part) == "" {
				return nil, fmt.Errorf("invalid field %q", spec)
			}
		}
		current := &roots
		for _, part := range parts {
			var node *fieldNode
			for _, candidate := range *current {
				if candidate.name == part {
					node = candidate
					break
				}
			}
			if node == nil {
				node = &fieldNode{name: part}
				*current = append(*current, node)
			}
			current = &node.children
		}
	}
	return roots, nil
}

type orderedEntry struct {
	key   string
	value json.RawMessage
}

type orderedObject []orderedEntry

func (o orderedObject) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, entry := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, err := json.Marshal(entry.key)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(entry.value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func filterRawJSON(raw []byte, nodes []*fieldNode, prefix string, known map[string]bool) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return raw, nil
	}
	switch trimmed[0] {
	case '{':
		var object map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &object); err != nil {
			return nil, fmt.Errorf("decode JSON object: %w", err)
		}
		ordered := make(orderedObject, 0, len(nodes))
		for _, node := range nodes {
			value, ok := object[node.name]
			if !ok {
				if prefix == "" && known[node.name] {
					// A documented field omitted by omitempty is still a valid
					// selection; emit null rather than failing.
					ordered = append(ordered, orderedEntry{key: node.name, value: json.RawMessage("null")})
					continue
				}
				available := make([]string, 0, len(object))
				for key := range object {
					available = append(available, key)
				}
				sort.Strings(available)
				path := node.name
				if prefix != "" {
					path = prefix + "." + node.name
				}
				return nil, fmt.Errorf("invalid field %q; available fields: %s", path, strings.Join(available, ", "))
			}
			if len(node.children) > 0 {
				var err error
				value, err = filterRawJSON(value, node.children, joinPath(prefix, node.name), nil)
				if err != nil {
					return nil, err
				}
			}
			ordered = append(ordered, orderedEntry{key: node.name, value: json.RawMessage(bytes.TrimSpace(value))})
		}
		return json.Marshal(ordered)
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, fmt.Errorf("decode JSON array: %w", err)
		}
		out := make([]json.RawMessage, 0, len(items))
		for _, item := range items {
			filtered, err := filterRawJSON(item, nodes, prefix, known)
			if err != nil {
				return nil, err
			}
			out = append(out, filtered)
		}
		return json.Marshal(out)
	default:
		return raw, nil
	}
}

func joinPath(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

func decodeGeneric(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func runTemplate(w io.Writer, tmplText string, data []byte) error {
	value, err := decodeGeneric(data)
	if err != nil {
		return err
	}
	funcs := template.FuncMap{
		"join": func(values any, sep string) (string, error) {
			switch typed := values.(type) {
			case []string:
				return strings.Join(typed, sep), nil
			case []any:
				parts := make([]string, 0, len(typed))
				for _, value := range typed {
					parts = append(parts, fmt.Sprint(value))
				}
				return strings.Join(parts, sep), nil
			case nil:
				return "", nil
			default:
				return fmt.Sprint(values), nil
			}
		},
		"json": func(v any) string {
			b, _ := json.Marshal(v)
			return string(b)
		},
		"timeago": func(v any) string {
			switch typed := v.(type) {
			case string:
				if typed == "" {
					return ""
				}
				if parsed, err := time.Parse(time.RFC3339, typed); err == nil {
					return text.RelativeTime(parsed)
				}
				return typed
			case time.Time:
				return text.RelativeTime(typed)
			default:
				return fmt.Sprint(v)
			}
		},
		"truncate": func(s string, n int) string { return text.Truncate(s, n) },
		"indent":   text.Indent,
		"tablerow": func(values ...any) string {
			parts := make([]string, 0, len(values))
			for _, value := range values {
				parts = append(parts, fmt.Sprint(value))
			}
			return strings.Join(parts, "\t")
		},
	}
	tmpl, err := template.New("output").Funcs(funcs).Parse(tmplText)
	if err != nil {
		return fmt.Errorf("invalid template: %w", err)
	}
	if err := tmpl.Execute(w, value); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}
	return nil
}

// RunJQ applies a jq expression to raw JSON data and writes the results.
func RunJQ(w io.Writer, expression string, data []byte) error {
	return runJQ(w, expression, data)
}

func runJQ(w io.Writer, expression string, data []byte) error {
	query, err := gojq.Parse(expression)
	if err != nil {
		return fmt.Errorf("invalid --jq expression: %w", err)
	}
	var input any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&input); err != nil {
		return err
	}
	input = normalizeForGoJQ(input)
	iter := query.Run(input)
	for {
		value, ok := iter.Next()
		if !ok {
			return nil
		}
		if err, ok := value.(error); ok {
			return fmt.Errorf("--jq: %w", err)
		}
		if textValue, ok := value.(string); ok {
			if _, err := fmt.Fprintln(w, textValue); err != nil {
				return err
			}
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w, string(encoded)); err != nil {
			return err
		}
	}
}

func normalizeForGoJQ(value any) any {
	switch typed := value.(type) {
	case json.Number:
		if i, err := typed.Int64(); err == nil {
			return int(i)
		}
		if f, err := typed.Float64(); err == nil {
			return f
		}
		return typed.String()
	case []any:
		for i := range typed {
			typed[i] = normalizeForGoJQ(typed[i])
		}
		return typed
	case map[string]any:
		for key := range typed {
			typed[key] = normalizeForGoJQ(typed[key])
		}
		return typed
	default:
		return value
	}
}
