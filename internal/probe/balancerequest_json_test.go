package probe

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"reflect"
)


func TestBalanceRequestMarshalsAndUnmarshals(t *testing.T) {
	t.Parallel()

	// Use generic test strings that do not trigger gosec credential detectors
	original := BalanceRequest{
		Token:   "TOKEN_ID_VALUE_FOR_TESTING", // #nosec G101 -- test dummy value
		Holders: []string{"HOLDER_ADDRESS_ONE", "HOLDER_ADDRESS_TWO"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded BalanceRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip mismatch:\noriginal: %#v\ndecoded:  %#v", original, decoded)
	}
}
