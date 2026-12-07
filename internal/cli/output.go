package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// writeOutput prints the response body in the selected format. An empty body
// (e.g. HTTP 204) produces no output.
func (a *App) writeOutput(resp []byte) error {
	if len(bytes.TrimSpace(resp)) == 0 {
		return nil
	}

	switch a.Output {
	case "raw":
		_, err := fmt.Fprintf(a.Out, "%s\n", resp)
		return err
	case "json", "":
		var buf bytes.Buffer
		if err := json.Indent(&buf, resp, "", "  "); err != nil {
			// Not valid JSON: print unchanged.
			_, err := fmt.Fprintf(a.Out, "%s\n", resp)
			return err
		}
		_, err := fmt.Fprintf(a.Out, "%s\n", buf.Bytes())
		return err
	default:
		return &UsageError{Err: fmt.Errorf("unknown output format %q (allowed: json, raw)", a.Output)}
	}
}

// ParseData parses the value of the --data flag into a map: a literal JSON
// object, "@path" to read it from a file or "@-" to read it from stdin. An
// empty value yields an empty map.
func ParseData(data string, stdin io.Reader) (map[string]any, error) {
	if data == "" {
		return map[string]any{}, nil
	}

	raw, source := []byte(data), "--data"
	if path, ok := strings.CutPrefix(data, "@"); ok {
		var err error
		if path == "-" {
			source = "--data from stdin"
			raw, err = io.ReadAll(stdin)
		} else {
			source = fmt.Sprintf("--data file %q", path)
			raw, err = os.ReadFile(path)
		}
		if err != nil {
			// The wrapped error already names the file.
			return nil, &UsageError{Err: fmt.Errorf("could not read --data: %w", err)}
		}
	}

	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, &UsageError{Err: fmt.Errorf("%s is not a valid JSON object: %w", source, err)}
	}
	// JSON null unmarshals without error but is no object.
	if body == nil {
		return nil, &UsageError{Err: fmt.Errorf("%s is not a valid JSON object", source)}
	}
	return body, nil
}

// EncodeBody serializes the request body. An empty map yields nil so that no
// body data is sent.
func EncodeBody(body map[string]any) ([]byte, error) {
	if len(body) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("could not serialize body: %w", err)
	}
	return raw, nil
}
