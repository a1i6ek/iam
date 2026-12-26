package store

import (
	"reflect"
	"testing"

	"github.com/a1i6ek/iam/internal/model"
)

func TestEverythingThatExpiresIsSwept(t *testing.T) {
	swept := map[reflect.Type]bool{}
	for _, table := range expiring {
		swept[reflect.TypeOf(table)] = true
	}

	for _, m := range model.All() {
		kind := reflect.TypeOf(m)
		if _, ok := kind.Elem().FieldByName("ExpiresAt"); ok && !swept[kind] {
			t.Errorf("%s has an ExpiresAt but is not in expiring", kind.Elem().Name())
		}
	}
}
