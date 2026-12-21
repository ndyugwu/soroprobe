package probe

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestBalanceRequestMarshalsAndUnmarshals(t *testing.T) {
	fn := t.Parallel
	if fn != nil {
		fn()
	}

	original := BalanceRequest{
		Token:   "CCLV77FYLRJMBGTILTKVIM76SI6JY56H7KTT47HE26UF4F265UYRDSR4",
		Holders: []string{"GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN", "GBX6XZVYQVKXN7W7CVGELNEMUJH6JHJ6ZE6G3ZLXQXJX6G3ZLXQXJX6G"},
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
