package merge

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type tomlDocument = map[string]interface{}

// MergeTOML deeply merges two TOML documents. Source values take precedence
// while unknown destination keys are preserved.
func MergeTOML(destination, source []byte) ([]byte, bool, error) {
	destTrimmed := bytes.TrimSpace(destination)
	sourceTrimmed := bytes.TrimSpace(source)
	if len(sourceTrimmed) == 0 {
		return destination, false, nil
	}
	if len(destTrimmed) == 0 {
		return source, true, nil
	}

	var destDoc tomlDocument
	if err := toml.Unmarshal(destTrimmed, &destDoc); err != nil {
		return nil, false, fmt.Errorf("parsing destination TOML: %w", err)
	}
	var sourceDoc tomlDocument
	if err := toml.Unmarshal(sourceTrimmed, &sourceDoc); err != nil {
		return nil, false, fmt.Errorf("parsing source TOML: %w", err)
	}

	deepMergeMap(destDoc, sourceDoc)

	merged, err := toml.Marshal(destDoc)
	if err != nil {
		return nil, false, err
	}

	normalizedDestination := strings.TrimSpace(string(destination))
	normalizedMerged := strings.TrimSpace(string(merged))

	changed := normalizedMerged != normalizedDestination
	return merged, changed, nil
}

func deepMergeMap(destination, source tomlDocument) {
	for key, sourceValue := range source {
		destinationValue, destinationExists := destination[key]
		sourceTable, sourceIsTable := asTomlMap(sourceValue)
		destinationTable, destinationIsTable := asTomlMap(destinationValue)
		if destinationExists && sourceIsTable && destinationIsTable {
			deepMergeMap(destinationTable, sourceTable)
			continue
		}

		destination[key] = sourceValue
	}
}

func asTomlMap(v interface{}) (tomlDocument, bool) {
	table, ok := v.(tomlDocument)
	return table, ok
}
