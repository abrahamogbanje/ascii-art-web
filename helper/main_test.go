package helper

import (
	"os"
	"testing"
)

//set the CWD once for the whole package
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
