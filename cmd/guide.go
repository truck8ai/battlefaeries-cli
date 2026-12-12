package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(guideCmd)
}

type orderedKV struct {
	Key   string
	Value interface{}
}

type orderedObject struct {
	Entries []orderedKV
}

func parseOrderedJSON(data []byte) (interface{}, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	val, err := decodeOrderedValue(dec)
	if err != nil {
		return nil, err
	}
	return val, nil
}

func decodeOrderedValue(dec *json.Decoder) (interface{}, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return tok, nil
	}
	switch delim {
	case '{':
		obj := &orderedObject{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyTok.(string)
			if !ok {
				return nil, fmt.Errorf("expected object key, got %T", keyTok)
			}
			val, err := decodeOrderedValue(dec)
			if err != nil {
				return nil, err
			}
			obj.Entries = append(obj.Entries, orderedKV{Key: key, Value: val})
		}
		// consume '}'
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return obj, nil
	case '[':
		var arr []interface{}
		for dec.More() {
			val, err := decodeOrderedValue(dec)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		// consume ']'
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return arr, nil
	default:
		return nil, fmt.Errorf("unexpected delimiter %q", delim)
	}
}

func formatGuideKey(key string) string {
	if key == "" {
		return ""
	}
	// Preserve keys that are ranges or ALL_CAPS_CODES as-is.
	if strings.ContainsAny(key, "-+") || (strings.ToUpper(key) == key && strings.Contains(key, "_")) {
		return key
	}

	var words []string
	var cur strings.Builder
	runes := []rune(key)
	for i, r := range runes {
		if r == '_' {
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
			continue
		}
		if i > 0 && unicode.IsUpper(r) && !unicode.IsUpper(runes[i-1]) {
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
		} else if i > 0 && unicode.IsDigit(r) && !unicode.IsDigit(runes[i-1]) {
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		words = append(words, cur.String())
	}

	acronyms := map[string]string{
		"hp":  "HP",
		"xp":  "XP",
		"ai":  "AI",
		"api": "API",
		"id":  "ID",
		"vs":  "vs",
		"pvp": "PvP",
	}

	for i, w := range words {
		lower := strings.ToLower(w)
		if repl, ok := acronyms[lower]; ok {
			words[i] = repl
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

func isScalar(v interface{}) bool {
	switch v.(type) {
	case string, json.Number, bool, nil:
		return true
	default:
		return false
	}
}

func formatScalar(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return "none"
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func isShortStringArray(arr []interface{}) bool {
	if len(arr) == 0 || len(arr) > 8 {
		return false
	}
	totalLen := 0
	for _, item := range arr {
		s, ok := item.(string)
		if !ok {
			return false
		}
		if len(s) > 24 {
			return false
		}
		totalLen += len(s)
	}
	return totalLen <= 80
}

func isCompactScalarObject(obj *orderedObject) bool {
	if len(obj.Entries) == 0 || len(obj.Entries) > 8 {
		return false
	}
	totalLen := 0
	for _, e := range obj.Entries {
		if !isScalar(e.Value) {
			if arr, ok := e.Value.([]interface{}); ok && isShortStringArray(arr) {
				for _, item := range arr {
					totalLen += len(formatScalar(item)) + 2
				}
				totalLen += len(e.Key) + 4
				continue
			}
			return false
		}
		valStr := formatScalar(e.Value)
		if len(valStr) > 36 {
			return false
		}
		totalLen += len(e.Key) + len(valStr) + 4
	}
	return totalLen <= 120
}

func formatCompactObject(obj *orderedObject) string {
	parts := make([]string, 0, len(obj.Entries))
	for _, e := range obj.Entries {
		var valStr string
		if arr, ok := e.Value.([]interface{}); ok {
			items := make([]string, len(arr))
			for i, item := range arr {
				items[i] = formatScalar(item)
			}
			valStr = strings.Join(items, ", ")
		} else {
			valStr = formatScalar(e.Value)
		}
		parts = append(parts, fmt.Sprintf("%s: %s", formatGuideKey(e.Key), valStr))
	}
	return strings.Join(parts, "  |  ")
}

func renderGuideValue(w io.Writer, val interface{}, indent int) {
	prefix := strings.Repeat("  ", indent)
	switch v := val.(type) {
	case *orderedObject:
		for _, e := range v.Entries {
			label := formatGuideKey(e.Key)
			switch sub := e.Value.(type) {
			case *orderedObject:
				if isCompactScalarObject(sub) {
					fmt.Fprintf(w, "%s%s: %s\n", prefix, label, formatCompactObject(sub))
				} else {
					fmt.Fprintf(w, "%s%s:\n", prefix, label)
					renderGuideValue(w, sub, indent+1)
				}
			case []interface{}:
				if isShortStringArray(sub) {
					items := make([]string, len(sub))
					for i, item := range sub {
						items[i] = formatScalar(item)
					}
					fmt.Fprintf(w, "%s%s: %s\n", prefix, label, strings.Join(items, ", "))
				} else {
					fmt.Fprintf(w, "%s%s:\n", prefix, label)
					renderGuideValue(w, sub, indent+1)
				}
			default:
				fmt.Fprintf(w, "%s%s: %s\n", prefix, label, formatScalar(sub))
			}
		}
	case []interface{}:
		for _, item := range v {
			if isScalar(item) {
				fmt.Fprintf(w, "%s- %s\n", prefix, formatScalar(item))
			} else if obj, ok := item.(*orderedObject); ok && isCompactScalarObject(obj) {
				fmt.Fprintf(w, "%s- %s\n", prefix, formatCompactObject(obj))
			} else {
				fmt.Fprintf(w, "%s-\n", prefix)
				renderGuideValue(w, item, indent+1)
			}
		}
	default:
		fmt.Fprintf(w, "%s%s\n", prefix, formatScalar(v))
	}
}

func renderGuideResponse(data []byte) (string, error) {
	var resp struct {
		Guide json.RawMessage `json:"guide"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("unexpected response: %w", err)
	}
	if len(resp.Guide) == 0 || string(resp.Guide) == "null" {
		return "", fmt.Errorf("guide data missing from response")
	}

	parsed, err := parseOrderedJSON(resp.Guide)
	if err != nil {
		return "", fmt.Errorf("failed to parse guide: %w", err)
	}
	rootObj, ok := parsed.(*orderedObject)
	if !ok {
		return "", fmt.Errorf("unexpected guide format")
	}

	var sb strings.Builder
	bold := color.New(color.Bold)
	cyan := color.New(color.FgCyan)

	bold.Fprintln(&sb, "  Battle Faeries - Game Guide")
	sb.WriteString(strings.Repeat("─", 50) + "\n\n")

	for _, section := range rootObj.Entries {
		cyan.Fprintf(&sb, "  %s\n", formatGuideKey(section.Key))
		renderGuideValue(&sb, section.Value, 2)
		sb.WriteString("\n")
	}

	sb.WriteString("  Use: bf guide --json  for full machine-readable guide\n")
	return sb.String(), nil
}

var guideCmd = &cobra.Command{
	Use:   "guide",
	Short: "Show game mechanics and strategy guide",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newPublicClient()

		data, err := c.Get("/guide")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		out, err := renderGuideResponse(data)
		if err != nil {
			return err
		}
		fmt.Print(out)
		return nil
	},
}
