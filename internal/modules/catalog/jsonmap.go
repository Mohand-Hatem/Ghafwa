package catalog

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONMap maps a PostgreSQL JSONB column (specs, options) to a Go map.
// Numbers read back from the database are float64, as with any JSON decoded into any.
type JSONMap map[string]any

// Value tells database/sql how to write a JSONMap into a JSONB column.
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil // the columns are NOT NULL, so a nil map is stored as {}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("JSONMap: encode: %w", err)
	}
	return string(data), nil
}

// Scan tells database/sql how to read a JSONB column into a JSONMap.
func (m *JSONMap) Scan(src any) error {
	var data []byte
	switch value := src.(type) {
	case []byte:
		data = value
	case string:
		data = []byte(value)
	case nil:
		*m = JSONMap{}
		return nil
	default:
		return fmt.Errorf("JSONMap: unsupported type %T", src)
	}

	// Decode into a fresh map: decoding into *m would merge with keys already in it.
	var decoded JSONMap
	if err := json.Unmarshal(data, &decoded); err != nil {
		return fmt.Errorf("JSONMap: decode: %w", err)
	}
	*m = decoded
	return nil
}
