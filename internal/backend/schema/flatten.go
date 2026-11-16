// 文件职责：展平并合并 CUE JSON Schema 导出的 allOf 约束。
// 消息字段及其类型约束降级由 schema.go 负责。
package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
)

const jsonAllOfKeyword = "allOf"

func flattenSchema(raw json.RawMessage) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	allOf, hasAllOf := fields[jsonAllOfKeyword]
	delete(fields, jsonAllOfKeyword)
	if hasAllOf {
		if err := mergeAllOf(fields, allOf); err != nil {
			return nil, err
		}
	}
	return json.Marshal(fields)
}

func mergeAllOf(fields map[string]json.RawMessage, allOf json.RawMessage) error {
	var parts []json.RawMessage
	if err := json.Unmarshal(allOf, &parts); err != nil {
		return fmt.Errorf("allOf must be an array: %w", err)
	}
	for _, part := range parts {
		flattened, err := flattenSchema(part)
		if err != nil {
			return err
		}
		if err := mergeSchemaPart(fields, flattened); err != nil {
			return err
		}
	}
	return nil
}

func mergeSchemaPart(fields map[string]json.RawMessage, rawPart json.RawMessage) error {
	var partFields map[string]json.RawMessage
	if err := json.Unmarshal(rawPart, &partFields); err != nil {
		return err
	}
	for key, value := range partFields {
		current, exists := fields[key]
		if !exists || bytes.Equal(current, value) {
			fields[key] = value
			continue
		}
		merged, err := mergeConstraint(key, current, value)
		if err != nil {
			return err
		}
		fields[key] = merged
	}
	return nil
}

func mergeConstraint(key string, current, next json.RawMessage) (json.RawMessage, error) {
	switch key {
	case jsonTypeKeyword:
		return mergeTypes(current, next)
	case jsonMinimumKeyword, jsonMaximumKeyword:
		return mergeBounds(key, current, next)
	case jsonMinLengthKeyword, jsonMaxLengthKeyword:
		return mergeLengths(key, current, next)
	default:
		return nil, fmt.Errorf("multiple incompatible JSON Schema %q constraints are unsupported", key)
	}
}

func mergeTypes(current, next json.RawMessage) (json.RawMessage, error) {
	var left, right string
	_ = json.Unmarshal(current, &left)
	_ = json.Unmarshal(next, &right)
	if Kind(left) == Number && Kind(right) == Integer || Kind(left) == Integer && Kind(right) == Number {
		return json.RawMessage(strconv.Quote(string(Integer))), nil
	}
	if left == right {
		return current, nil
	}
	return nil, fmt.Errorf("incompatible JSON Schema types %q and %q", left, right)
}

func mergeBounds(key string, current, next json.RawMessage) (json.RawMessage, error) {
	var left, right big.Rat
	if _, ok := left.SetString(string(current)); !ok {
		return nil, fmt.Errorf("invalid numeric JSON Schema bound %s", current)
	}
	if _, ok := right.SetString(string(next)); !ok {
		return nil, fmt.Errorf("invalid numeric JSON Schema bound %s", next)
	}
	comparison := left.Cmp(&right)
	if key == jsonMinimumKeyword && comparison >= 0 || key == jsonMaximumKeyword && comparison <= 0 {
		return current, nil
	}
	return next, nil
}

func mergeLengths(key string, current, next json.RawMessage) (json.RawMessage, error) {
	left, leftErr := strconv.ParseInt(string(current), 10, 64)
	right, rightErr := strconv.ParseInt(string(next), 10, 64)
	if leftErr != nil || rightErr != nil {
		return nil, fmt.Errorf("invalid JSON Schema length constraint")
	}
	if key == jsonMinLengthKeyword && left >= right || key == jsonMaxLengthKeyword && left <= right {
		return current, nil
	}
	return next, nil
}
