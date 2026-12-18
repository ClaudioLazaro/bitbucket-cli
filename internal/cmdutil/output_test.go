package cmdutil

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

type sampleAuthor struct {
	Login string `json:"login"`
}

type sampleItem struct {
	ID     int          `json:"id"`
	Name   string       `json:"name"`
	Author sampleAuthor `json:"author"`
	Hidden string       `json:"-"`
}

type embeddedItem struct {
	*sampleItem
	Extra string `json:"extra"`
}

func TestPrintJSONFiltersAndNestsFields(t *testing.T) {
	o := &OutputFlags{}
	o.JSON.Enabled = true
	o.JSON.Fields = []string{"name", "author.login"}
	var buf bytes.Buffer
	value := []sampleItem{{ID: 9007199254740993, Name: "widget", Author: sampleAuthor{Login: "me"}}}
	if err := o.Print(&buf, value); err != nil {
		t.Fatalf("Print: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"name": "widget"`) || !strings.Contains(out, `"login": "me"`) {
		t.Fatalf("output = %s", out)
	}
	if strings.Contains(out, `"id"`) || strings.Contains(out, `"hidden"`) || strings.Contains(out, `"Hidden"`) {
		t.Fatalf("unexpected fields in output: %s", out)
	}
	if idxName, idxAuthor := strings.Index(out, `"name"`), strings.Index(out, `"author"`); idxName > idxAuthor {
		t.Fatalf("field order not preserved: %s", out)
	}
}

func TestPrintJSONPreservesLargeNumbers(t *testing.T) {
	o := &OutputFlags{}
	o.JSON.Enabled = true
	o.JSON.Fields = []string{"id"}
	var buf bytes.Buffer
	if err := o.Print(&buf, []sampleItem{{ID: 9007199254740993}}); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if !strings.Contains(buf.String(), "9007199254740993") {
		t.Fatalf("large number lost precision: %s", buf.String())
	}
}

func TestPrintJSONRejectsUnknownField(t *testing.T) {
	o := &OutputFlags{}
	o.JSON.Enabled = true
	o.JSON.Fields = []string{"missing"}
	var buf bytes.Buffer
	err := o.Print(&buf, sampleItem{ID: 1, Name: "x"})
	if err == nil {
		t.Fatal("expected an error for an unknown field")
	}
	if !strings.Contains(err.Error(), `invalid field "missing"`) || !strings.Contains(err.Error(), "available fields:") {
		t.Fatalf("err = %v", err)
	}
}

func TestPrintJSONKnownFieldsValidatesEmptyLists(t *testing.T) {
	o := AddOutputFlags(newTestCommand(), "id", "name")
	o.JSON.Enabled = true
	o.JSON.Fields = []string{"bogus"}
	err := o.Print(&bytes.Buffer{}, []sampleItem{})
	if err == nil || !strings.Contains(err.Error(), "id, name") {
		t.Fatalf("err = %v, want known field list", err)
	}
}

func TestPrintJSONKnownFieldMissingBecomesNull(t *testing.T) {
	type withOptional struct {
		ID       int    `json:"id"`
		Comments string `json:"comments,omitempty"`
	}
	o := AddOutputFlags(newTestCommand(), "id", "comments")
	o.JSON.Enabled = true
	o.JSON.Fields = []string{"comments"}
	var buf bytes.Buffer
	if err := o.Print(&buf, withOptional{ID: 1}); err != nil {
		t.Fatalf("Print: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"comments": null`) || strings.Contains(out, `"id"`) {
		t.Fatalf("output = %q", out)
	}
}

func TestPrintJQ(t *testing.T) {
	o := &OutputFlags{JQ: ".[] | .name"}
	var buf bytes.Buffer
	if err := o.Print(&buf, []sampleItem{{Name: "alpha"}, {Name: "beta"}}); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if buf.String() != "alpha\nbeta\n" {
		t.Fatalf("output = %q", buf.String())
	}

	o = &OutputFlags{JQ: ".name", Template: "{{.name}}"}
	if err := o.Print(&bytes.Buffer{}, sampleItem{Name: "x"}); err == nil {
		t.Fatal("expected --jq + --template error")
	}
}

func TestPrintTemplateFuncs(t *testing.T) {
	o := &OutputFlags{Template: `{{truncate .name 6}}|{{timeago .when}}|{{tablerow .id .name}}`}
	var buf bytes.Buffer
	when := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	if err := o.Print(&buf, map[string]any{"name": "widgets", "when": when, "id": 7}); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if got := buf.String(); got != "wid...|2h ago|7\twidgets" {
		t.Fatalf("output = %q", got)
	}
}

func TestPrintTemplateJoinOnArrays(t *testing.T) {
	o := &OutputFlags{Template: `{{join .tags ","}}`}
	var buf bytes.Buffer
	if err := o.Print(&buf, map[string]any{"tags": []string{"a", "b"}}); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if buf.String() != "a,b" {
		t.Fatalf("output = %q", buf.String())
	}
}

func TestJSONFieldsReflectsEmbeddedFields(t *testing.T) {
	fields := JSONFields(embeddedItem{})
	joined := strings.Join(fields, ",")
	for _, want := range []string{"id", "name", "author", "extra"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("fields = %v, missing %s", fields, want)
		}
	}
}

func TestBuildFieldTreeRejectsEmptySegment(t *testing.T) {
	if _, err := buildFieldTree([]string{"a..b"}); err == nil {
		t.Fatal("expected an error for an empty path segment")
	}
}
