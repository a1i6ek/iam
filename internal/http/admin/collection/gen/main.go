// Command gen writes the example request bodies of the API collections; run
// it from the module's root after a request type changes.
package main

import (
	"log"
	"os"

	"github.com/a1i6ek/iam/internal/http/admin/collection/bodygen"
)

func main() {
	source, err := bodygen.Source(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(bodygen.Output, source, 0o644); err != nil {
		log.Fatal(err)
	}
}
