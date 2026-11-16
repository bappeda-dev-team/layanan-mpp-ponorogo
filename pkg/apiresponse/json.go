package apiresponse

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// MarshalJSON normalizes response keys without changing payload field order or stored JSON.
func (r Response[T]) MarshalJSON() ([]byte, error) {
	raw, err := json.Marshal(r.Data)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var data bytes.Buffer
	if err = writeCamelValue(decoder, &data); err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		StatusCode int             `json:"statusCode"`
		Success    bool            `json:"success"`
		Message    string          `json:"message"`
		Data       json.RawMessage `json:"data"`
	}{r.StatusCode, r.Success, r.Message, json.RawMessage(data.Bytes())})
}
func camelKey(key string) string {
	parts := strings.Split(key, ".")
	for i, p := range parts {
		words := strings.Split(p, "_")
		var b strings.Builder
		b.WriteString(words[0])
		for _, word := range words[1:] {
			r := []rune(word)
			if len(r) > 0 {
				r[0] = unicode.ToUpper(r[0])
				b.WriteString(string(r))
			}
		}
		parts[i] = b.String()
	}
	return strings.Join(parts, ".")
}
func writeCamelValue(decoder *json.Decoder, out *bytes.Buffer) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if delim, ok := token.(json.Delim); ok {
		switch delim {
		case '{':
			out.WriteByte('{')
			seen := map[string]bool{}
			first := true
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return err
				}
				key, ok := keyToken.(string)
				if !ok {
					return fmt.Errorf("invalid response field")
				}
				key = camelKey(key)
				if seen[key] {
					return fmt.Errorf("duplicate response field after camelCase conversion")
				}
				seen[key] = true
				if !first {
					out.WriteByte(',')
				}
				first = false
				b, _ := json.Marshal(key)
				out.Write(b)
				out.WriteByte(':')
				if err = writeCamelValue(decoder, out); err != nil {
					return err
				}
			}
			if _, err = decoder.Token(); err != nil {
				return err
			}
			out.WriteByte('}')
			return nil
		case '[':
			out.WriteByte('[')
			first := true
			for decoder.More() {
				if !first {
					out.WriteByte(',')
				}
				first = false
				if err = writeCamelValue(decoder, out); err != nil {
					return err
				}
			}
			if _, err = decoder.Token(); err != nil {
				return err
			}
			out.WriteByte(']')
			return nil
		default:
			return fmt.Errorf("invalid response delimiter")
		}
	}
	b, err := json.Marshal(token)
	if err != nil {
		return err
	}
	out.Write(b)
	return nil
}
