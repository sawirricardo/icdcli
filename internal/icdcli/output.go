package icdcli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
)

var htmlTagRE = regexp.MustCompile(`<[^>]*>`)

func writeJSON(out io.Writer, data []byte, pretty bool) error {
	trimmed := bytes.TrimSpace(data)
	if !pretty {
		_, err := out.Write(append(trimmed, '\n'))
		return err
	}

	var formatted bytes.Buffer
	if err := json.Indent(&formatted, trimmed, "", "  "); err != nil {
		_, writeErr := out.Write(append(trimmed, '\n'))
		return writeErr
	}
	formatted.WriteByte('\n')
	_, err := out.Write(formatted.Bytes())
	return err
}

func writeSummary(out io.Writer, data []byte) error {
	var payload any
	if err := json.Unmarshal(data, &payload); err != nil {
		return writeJSON(out, data, true)
	}

	if root, ok := payload.(map[string]any); ok {
		if entities, ok := arrayField(root, "destinationEntities"); ok {
			return writeEntityListSummary(out, entities)
		}
		if entities, ok := arrayField(root, "child"); ok {
			if err := writeSingleEntitySummary(out, root); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(out)
			_, _ = fmt.Fprintln(out, "Children:")
			return writeURIList(out, entities)
		}
		if err := writeSingleEntitySummary(out, root); err == nil {
			return nil
		}
	}

	return writeJSON(out, data, true)
}

func writeEntityListSummary(out io.Writer, entities []any) error {
	if len(entities) == 0 {
		_, err := fmt.Fprintln(out, "No entities found.")
		return err
	}
	for i, raw := range entities {
		entity, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		code := firstText(entity, "theCode", "code", "stemCode")
		title := firstText(entity, "title", "label", "matchedTitle")
		uri := firstText(entity, "id", "@id", "stemId")
		score := firstText(entity, "score", "matchScore")
		if code == "" {
			code = "-"
		}
		if title == "" {
			title = "(untitled)"
		}
		if score != "" {
			_, _ = fmt.Fprintf(out, "%2d. %-12s %s  score=%s\n", i+1, code, title, score)
		} else {
			_, _ = fmt.Fprintf(out, "%2d. %-12s %s\n", i+1, code, title)
		}
		if uri != "" {
			_, _ = fmt.Fprintf(out, "    %s\n", uri)
		}
	}
	return nil
}

func writeSingleEntitySummary(out io.Writer, entity map[string]any) error {
	title := firstText(entity, "title", "label", "name", "matchingText")
	code := firstText(entity, "theCode", "code")
	uri := firstText(entity, "@id", "id", "linearizationURI", "foundationURI")
	score := firstText(entity, "matchScore", "score")
	definition := firstText(entity, "definition")

	if title == "" && code == "" && uri == "" && score == "" && definition == "" {
		return fmt.Errorf("no summary fields found")
	}
	if code != "" {
		_, _ = fmt.Fprintf(out, "Code: %s\n", code)
	}
	if title != "" {
		_, _ = fmt.Fprintf(out, "Title: %s\n", title)
	}
	if uri != "" {
		_, _ = fmt.Fprintf(out, "URI: %s\n", uri)
	}
	if score != "" {
		_, _ = fmt.Fprintf(out, "Score: %s\n", score)
	}
	if definition != "" {
		_, _ = fmt.Fprintf(out, "Definition: %s\n", definition)
	}
	return nil
}

func writeURIList(out io.Writer, values []any) error {
	for _, value := range values {
		text := cleanText(textValue(value))
		if text != "" {
			_, _ = fmt.Fprintf(out, "- %s\n", text)
		}
	}
	return nil
}

func arrayField(root map[string]any, key string) ([]any, bool) {
	value, ok := root[key]
	if !ok {
		return nil, false
	}
	items, ok := value.([]any)
	return items, ok
}

func firstText(m map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := m[key]; ok {
			if text := cleanText(textValue(value)); text != "" {
				return text
			}
		}
	}
	return ""
}

func textValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return fmt.Sprintf("%.4g", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case map[string]any:
		for _, key := range []string{"@value", "label", "title", "value"} {
			if text := textValue(v[key]); text != "" {
				return text
			}
		}
	case []any:
		for _, item := range v {
			if text := textValue(item); text != "" {
				return text
			}
		}
	}
	return ""
}

func cleanText(text string) string {
	text = html.UnescapeString(text)
	text = htmlTagRE.ReplaceAllString(text, "")
	text = strings.Join(strings.Fields(text), " ")
	return text
}
