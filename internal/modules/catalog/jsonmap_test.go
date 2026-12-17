package catalog

import "testing"

func TestJSONMap_Value(t *testing.T) {
	testCases := []struct {
		name string
		in   JSONMap
		want string
	}{
		{"filled map", JSONMap{"size": "120x200"}, `{"size":"120x200"}`},
		{"empty map", JSONMap{}, `{}`},
		{"nil map is stored as an empty object", nil, `{}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := testCase.in.Value()
			if err != nil {
				t.Fatalf("Value: %v", err)
			}
			if got != testCase.want {
				t.Errorf("got %v, want %s", got, testCase.want)
			}
		})
	}
}

func TestJSONMap_Scan(t *testing.T) {
	testCases := []struct {
		name    string
		src     any
		wantKey string
		wantErr bool
	}{
		{"from bytes", []byte(`{"color":"Navy"}`), "color", false},
		{"from string", `{"color":"Navy"}`, "color", false},
		{"from NULL", nil, "", false},
		{"unsupported type", 42, "", true},
		{"invalid JSON", []byte(`{not json`), "", true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var got JSONMap
			err := got.Scan(testCase.src)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("got error %v, want error: %v", err, testCase.wantErr)
			}
			if testCase.wantKey != "" && got[testCase.wantKey] != "Navy" {
				t.Errorf("got %v, want key %q = Navy", got, testCase.wantKey)
			}
		})
	}
}

func TestJSONMap_ScanReplacesExistingKeys(t *testing.T) {
	m := JSONMap{"old": "value"}
	if err := m.Scan([]byte(`{"new":"value"}`)); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if _, stillThere := m["old"]; stillThere {
		t.Errorf("Scan must replace the map, but the old key survived: %v", m)
	}
}

func TestJSONMap_NumbersComeBackAsFloat64(t *testing.T) {
	var m JSONMap
	if err := m.Scan([]byte(`{"thickness_cm":25}`)); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if _, ok := m["thickness_cm"].(float64); !ok {
		t.Errorf("got %T, want float64", m["thickness_cm"])
	}
}
