// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package helper_test

import (
	"os"
	"testing"

	"github.com/cinar/indicator/v2/helper"
)

func TestCloseAndLogError(t *testing.T) {
	file, err := os.CreateTemp(os.TempDir(), "closer")
	if err != nil {
		t.Fatal(err)
	}

	helper.CloseAndLogError(file, "")
	helper.CloseAndLogError(file, "")
}
