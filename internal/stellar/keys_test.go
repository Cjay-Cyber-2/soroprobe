package stellar_test

import "fmt"
import "github.com/soroworks/soroprobe/internal/stellar"

func ExampleDataKey() {
	// DataKey is a function, so this demonstrates its usage or we invoke it if applicable.
	// Since DataKey is a function, we do not instantiate it as a struct.
	// Let's call DataKey with dummy arguments or test it appropriately.
	addr := xdr.ScAddress{}
	val := xdr.ScVal{}
	key := stellar.DataKey(addr, val, xdr.ContractDataDurabilityPersistent)
	fmt.Println(key.Type)
	// Output:
	// ledgerKeyContractData
}
