package logger

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sort"
	"time"
)

type JSONHandler struct {
	out   io.Writer
	opts  slog.HandlerOptions
	attrs []slog.Attr
	group string
}

func NewJSONHandler(out io.Writer, opts slog.HandlerOptions) slog.Handler {
	return &JSONHandler{
		out:  out,
		opts: opts,
	}
}

func (h *JSONHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

type orderedMap struct {
	keys   []string
	values map[string]interface{}
}

func newOrderedMap() *orderedMap {
	return &orderedMap{
		keys:   make([]string, 0),
		values: make(map[string]interface{}),
	}
}

func (om *orderedMap) Set(key string, value interface{}) {
	if _, exists := om.values[key]; !exists {
		om.keys = append(om.keys, key)
	}
	om.values[key] = value
}

func (om *orderedMap) MarshalJSON() ([]byte, error) {
	// Manually build JSON to preserve order
	result := "{"
	for i, key := range om.keys {
		if i > 0 {
			result += ","
		}
		keyJSON, _ := json.Marshal(key)
		valueJSON, _ := json.Marshal(om.values[key])
		result += string(keyJSON) + ":" + string(valueJSON)
	}
	result += "}"
	return []byte(result), nil
}

func (h *JSONHandler) Handle(_ context.Context, r slog.Record) error {
	output := newOrderedMap()

	// Add fields in specific order
	output.Set("timestamp", r.Time.Format(time.RFC3339))
	output.Set("level", r.Level.String())
	output.Set("service", serviceName)
	output.Set("hostname", hostname)

	// Extract attributes
	var action, message string
	var requestID string
	var durationMS interface{}
	extraFields := make(map[string]interface{})
	var extraKeys []string

	r.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "action":
			action = a.Value.String()
		case "request_id":
			requestID = a.Value.String()
		case "duration_ms":
			durationMS = a.Value.Any()
		case "message":
			message = a.Value.String()
		default:
			// Handle groups
			if a.Value.Kind() == slog.KindGroup {
				groupAttrs := a.Value.Group()
				groupMap := make(map[string]interface{})
				for _, attr := range groupAttrs {
					groupMap[attr.Key] = attr.Value.Any()
				}
				extraFields[a.Key] = groupMap
			} else {
				extraFields[a.Key] = a.Value.Any()
			}
			extraKeys = append(extraKeys, a.Key)
		}
		return true
	})

	// Add handler's pre-configured attributes
	for _, attr := range h.attrs {
		if _, exists := extraFields[attr.Key]; !exists {
			if attr.Value.Kind() == slog.KindGroup {
				groupAttrs := attr.Value.Group()
				groupMap := make(map[string]interface{})
				for _, a := range groupAttrs {
					groupMap[a.Key] = a.Value.Any()
				}
				extraFields[attr.Key] = groupMap
			} else {
				extraFields[attr.Key] = attr.Value.Any()
			}
			extraKeys = append(extraKeys, attr.Key)
		}
	}

	// Add optional fields in order
	if requestID != "" {
		output.Set("request_id", requestID)
	}

	if action != "" {
		output.Set("action", action)
	}

	// Set message
	if message != "" {
		output.Set("message", message)
	} else if r.Message != "" {
		output.Set("message", r.Message)
	}

	if durationMS != nil {
		output.Set("duration_ms", durationMS)
	}

	// Add extra fields in sorted order for consistency
	sort.Strings(extraKeys)
	for _, key := range extraKeys {
		if val, exists := extraFields[key]; exists {
			output.Set(key, val)
		}
	}

	// Encode to JSON
	data, err := output.MarshalJSON()
	if err != nil {
		return err
	}
	_, err = h.out.Write(append(data, '\n'))
	return err
}

func (h *JSONHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	copy(newAttrs[len(h.attrs):], attrs)

	return &JSONHandler{
		out:   h.out,
		opts:  h.opts,
		attrs: newAttrs,
		group: h.group,
	}
}

func (h *JSONHandler) WithGroup(name string) slog.Handler {
	return &JSONHandler{
		out:   h.out,
		opts:  h.opts,
		attrs: h.attrs,
		group: name,
	}
}
