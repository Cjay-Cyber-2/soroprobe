package stellar_test

import (
	"fmt"

	"github.com/soroworks/soroprobe/internal/stellar"
)

func ExampleDataKey() {
	key := stellar.DataKey{Name: "balance"}
	fmt.Println(key.Name)
	// Output:
	// balance
}
