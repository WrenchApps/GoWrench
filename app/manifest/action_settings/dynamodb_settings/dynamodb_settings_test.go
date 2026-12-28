package dynamodb_settings

import "testing"

func TestListKey(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   *DynamoDbKeySettings
		valid bool
	}{
		{"scan", nil, true},
		{"query", &DynamoDbKeySettings{PartitionKeyValue: "A"}, true},
		{"missing partition", &DynamoDbKeySettings{}, false},
		{"unexpected sort key", &DynamoDbKeySettings{PartitionKeyValue: "A", SortKeyValue: "01"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := DynamoDbSettings{TableId: "events", Command: DynamoDbCommandList, Key: tc.key}
			if result := s.Valid(); result.IsSuccess() != tc.valid {
				t.Fatalf("unexpected validation: %v", result.GetErrors())
			}
		})
	}
}
