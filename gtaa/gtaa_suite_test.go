package gtaa_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGlobalTacticalAssetAllocation(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Global Tactical Asset Allocation Suite")
}
