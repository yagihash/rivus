package valuecalls

import (
	"os"
	"testing"

	"github.com/yagihash/rivus/internal/testutil/memguard"
)

func TestMain(m *testing.M) {
	memguard.Start()
	os.Exit(m.Run())
}
