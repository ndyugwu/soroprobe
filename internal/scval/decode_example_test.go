package scval_test

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
	"github.com/soroworks/soroprobe/internal/scval"
)

func ExampleDecode() {
	val := xdr.ScVal{
		Type: xdr.ScValTypeScvI32,
		I32:  xdr.Int32(42).Ptr(),
	}
	decoded, err := scval.Decode(val)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%d\n", decoded)
	// Output:
	// 42
}
