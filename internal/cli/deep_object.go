package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/getlago/lago-cli/internal/apperr"
	"github.com/getlago/lago-cli/internal/generated"
)

// deepObjectStyle is the OpenAPI style of an object query parameter sent as
// name[key]=value. lago-api permits only a hash for these params and drops a raw string
// without an error, so the CLI never sends the flag value as one string.
const deepObjectStyle = "deepObject"

// deepObjectExamples returns the two accepted forms of a deepObject flag, built from
// the first key of the spec example: a JSON object and a key=value pair.
func deepObjectExamples(parameter generated.Parameter) (string, string) {
	key, value := "key", "value"
	if example, err := decodeDeepObject(parameter.Example); err == nil && len(example) > 0 {
		keys := make([]string, 0, len(example))
		for name := range example {
			keys = append(keys, name)
		}
		sort.Strings(keys)
		key = keys[0]
		first := example[key]
		if items, ok := first.([]any); ok && len(items) > 0 {
			first = items[0]
		}
		if text, err := deepObjectText(key, first); err == nil {
			value = text
		}
	}
	encoded, _ := json.Marshal(map[string]string{key: value})
	flag := "--" + parameter.Flag
	return fmt.Sprintf("%s %s", flag, shellQuoteArgument(string(encoded))), fmt.Sprintf("%s %s", flag, shellQuoteArgument(key+"="+value))
}

// shellQuoteArgument single-quotes an example argument when it holds anything a shell
// would interpret, so the help can be pasted as is.
func shellQuoteArgument(value string) string {
	if value != "" && strings.IndexFunc(value, func(r rune) bool {
		return !(r == '=' || r == '.' || r == '_' || r == '-' || r == '/' || r == ':' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
	}) < 0 {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// deepObjectHelp is appended to the flag description so the help shows both forms.
func deepObjectHelp(parameter generated.Parameter) string {
	jsonForm, pairForm := deepObjectExamples(parameter)
	help := fmt.Sprintf("Pass a JSON object, such as %s, or key=value pairs, such as %s; repeat the flag for more pairs", jsonForm, pairForm)
	if parameter.ArrayValues {
		help += " or more values of one key"
	}
	return help + "."
}

func deepObjectError(parameter generated.Parameter, problem string) error {
	jsonForm, pairForm := deepObjectExamples(parameter)
	return apperr.New(apperr.ExitUsage, fmt.Sprintf("--%s: %s", parameter.Flag, problem),
		fmt.Sprintf("Pass a JSON object, such as %s, or key=value pairs, such as %s.", jsonForm, pairForm))
}

// deepObjectQuery encodes the values of a repeatable deepObject flag as
// name[key]=value, or name[key][]=value for list values. Each value is either one JSON
// object or one key=value pair, also written in the spec form name[key]=value. The
// query keys are sorted when encoded, so the request is the same on each run.
func deepObjectQuery(parameter generated.Parameter, raws []string) (url.Values, error) {
	values := map[string][]string{}
	lists := map[string]bool{}
	sawJSON, sawPair := false, false
	for _, raw := range raws {
		if strings.HasPrefix(strings.TrimLeft(raw, " \t\r\n"), "{") {
			if sawJSON || sawPair {
				return nil, deepObjectError(parameter, "a JSON object cannot be combined with another value on the same flag")
			}
			sawJSON = true
			object, err := decodeDeepObject(raw)
			var duplicate duplicateKeyError
			if errors.As(err, &duplicate) {
				return nil, deepObjectError(parameter, fmt.Sprintf("key %q is given twice in the JSON object", string(duplicate)))
			}
			if err != nil {
				return nil, deepObjectError(parameter, "invalid JSON object: "+err.Error())
			}
			for key, value := range object {
				if err := validDeepObjectKey(key); err != nil {
					return nil, deepObjectError(parameter, err.Error())
				}
				items, isList := value.([]any)
				if !isList {
					text, err := deepObjectText(key, value)
					if err != nil {
						return nil, deepObjectError(parameter, err.Error())
					}
					values[key] = []string{text}
					continue
				}
				if !parameter.ArrayValues {
					return nil, deepObjectError(parameter, fmt.Sprintf("key %q has a list, but this flag accepts one string per key", key))
				}
				if len(items) == 0 {
					return nil, deepObjectError(parameter, fmt.Sprintf("key %q has an empty list", key))
				}
				for _, item := range items {
					text, err := deepObjectText(key, item)
					if err != nil {
						return nil, deepObjectError(parameter, err.Error())
					}
					values[key] = append(values[key], text)
				}
				lists[key] = true
			}
			continue
		}
		if sawJSON {
			return nil, deepObjectError(parameter, "a JSON object cannot be combined with another value on the same flag")
		}
		sawPair = true
		key, value, found := strings.Cut(raw, "=")
		if !found {
			return nil, deepObjectError(parameter, fmt.Sprintf("%q is neither a JSON object nor a key=value pair", raw))
		}
		// Spaces around a key would be sent inside the brackets, which the API ignores.
		key = strings.TrimSpace(key)
		// The spec descriptions show several pairs joined with &, which would be sent
		// as one value holding the rest of the pairs.
		if strings.Contains(value, "&"+parameter.Name+"[") {
			return nil, deepObjectError(parameter, fmt.Sprintf("%q holds several pairs joined with &; pass each pair with its own --%s", raw, parameter.Flag))
		}
		list := false
		if open := strings.Index(key, "["); open > 0 {
			if prefix := key[:open]; prefix != parameter.Name {
				return nil, deepObjectError(parameter, fmt.Sprintf("%q names %s, expected %s[key]=value", raw, prefix, parameter.Name))
			}
			inner := key[open:]
			if strings.HasSuffix(inner, "[]") {
				list = true
				inner = strings.TrimSuffix(inner, "[]")
			}
			if len(inner) < 2 || !strings.HasPrefix(inner, "[") || !strings.HasSuffix(inner, "]") {
				return nil, deepObjectError(parameter, fmt.Sprintf("%q is not in the form %s[key]=value", raw, parameter.Name))
			}
			key = inner[1 : len(inner)-1]
		}
		if err := validDeepObjectKey(key); err != nil {
			return nil, deepObjectError(parameter, err.Error())
		}
		if list && !parameter.ArrayValues {
			return nil, deepObjectError(parameter, fmt.Sprintf("key %q has a list, but this flag accepts one string per key", key))
		}
		if _, exists := values[key]; exists {
			if !parameter.ArrayValues {
				return nil, deepObjectError(parameter, fmt.Sprintf("key %q is given twice, but this flag accepts one string per key", key))
			}
			list = true
		}
		if list {
			lists[key] = true
		}
		values[key] = append(values[key], value)
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	query := make(url.Values, len(keys))
	for _, key := range keys {
		name := parameter.Name + "[" + key + "]"
		if lists[key] {
			name += "[]"
		}
		for _, value := range values[key] {
			query.Add(name, value)
		}
	}
	return query, nil
}

// duplicateKeyError names a key given twice in one JSON object. encoding/json keeps the
// last value silently, which would differ from a repeated key=value pair.
type duplicateKeyError string

func (e duplicateKeyError) Error() string { return fmt.Sprintf("key %q is given twice", string(e)) }

// decodeDeepObject reads one JSON object token by token, so a duplicate key is refused
// rather than overwritten.
func decodeDeepObject(raw string) (map[string]any, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if token, err := decoder.Token(); err != nil {
		return nil, err
	} else if token != json.Delim('{') {
		return nil, errors.New("expected an object")
	}
	object := map[string]any{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, _ := token.(string)
		if _, exists := object[key]; exists {
			return nil, duplicateKeyError(key)
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		object[key] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the object")
	}
	return object, nil
}

func validDeepObjectKey(key string) error {
	if key == "" {
		return errors.New("a key is empty")
	}
	if strings.ContainsAny(key, "[]") {
		return fmt.Errorf("key %q contains [ or ]", key)
	}
	return nil
}

// deepObjectText returns a JSON scalar as the text sent in the query: strings as is,
// numbers as written, booleans as true or false.
func deepObjectText(key string, value any) (string, error) {
	switch typed := value.(type) {
	case string:
		return typed, nil
	case json.Number:
		return typed.String(), nil
	case bool:
		return strconv.FormatBool(typed), nil
	case nil:
		return "", fmt.Errorf("key %q is null", key)
	default:
		return "", fmt.Errorf("key %q has a nested object or list", key)
	}
}
