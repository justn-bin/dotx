package merge

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type jsonDocument = map[string]interface{}

func MergeJSON(destination, source []byte) ([]byte, bool, error) {
	destTrimmed := bytes.TrimSpace(destination)
	sourceTrimmed := bytes.TrimSpace(source)
	if len(sourceTrimmed) == 0 {
		return destination, false, nil
	}
	if len(destTrimmed) == 0 {
		formatted, err := formatJSON(sourceTrimmed, "source")
		return formatted, true, err
	}

	var destDoc jsonDocument
	if err := json.Unmarshal(destTrimmed, &destDoc); err != nil {
		return nil, false, fmt.Errorf("parsing destination JSON: %w", err)
	}
	var sourceDoc jsonDocument
	if err := json.Unmarshal(sourceTrimmed, &sourceDoc); err != nil {
		return nil, false, fmt.Errorf("parsing source JSON: %w", err)
	}

	deepMergeJSON(destDoc, sourceDoc)

	merged, err := json.MarshalIndent(destDoc, "", "  ")
	if err != nil {
		return nil, false, err
	}
	merged = append(merged, '\n')

	normalizedDestination, err := formatJSON(destTrimmed, "destination")
	if err != nil {
		return nil, false, err
	}
	return merged, !bytes.Equal(merged, normalizedDestination), nil
}

func deepMergeJSON(destination, source jsonDocument) {
	for key, sourceValue := range source {
		destinationValue, destinationExists := destination[key]
		sourceObject, sourceIsObject := asJSONMap(sourceValue)
		destinationObject, destinationIsObject := asJSONMap(destinationValue)
		if destinationExists && sourceIsObject && destinationIsObject {
			deepMergeJSON(destinationObject, sourceObject)
			continue
		}
		destination[key] = sourceValue
	}
}

func asJSONMap(v interface{}) (jsonDocument, bool) {
	object, ok := v.(map[string]interface{})
	return object, ok
}

func formatJSON(data []byte, label string) ([]byte, error) {
	var doc interface{}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parsing %s JSON: %w", label, err)
	}
	formatted, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	formatted = append(formatted, '\n')
	return formatted, nil
}
