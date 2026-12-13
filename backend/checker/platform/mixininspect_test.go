package platform

import (
	"testing"

	checkerutils "dex/backend/checker/utils"
)

func TestInspectClassTargets(t *testing.T) {
	data := targetFixture()
	details := InspectMixinClasses([]checkerutils.MixinFile{{Name: "test.json", Data: "{}", Registered: true, Environment: "common", Classes: []checkerutils.MixinClass{{Name: "example/Test.class", Side: "common", Bytes: data}}}})
	if len(details) != 1 || len(details[0].Targets) != 4 || !details[0].RemapDisabled || details[0].Status != "risk" {
		t.Fatalf("%+v", details)
	}
}
func TestInspectClientClassReference(t *testing.T) {
	d := InspectMixinClasses([]checkerutils.MixinFile{{Data: "{}", Registered: true, Classes: []checkerutils.MixinClass{{Name: "test.class", Side: "client", Bytes: clientRefClass()}}}})
	if len(d) != 1 || len(d[0].ClientReferences) == 0 || d[0].Status != "isolated" {
		t.Fatalf("%+v", d)
	}
}

func TestInspectionPreservesIndependentEvidence(t *testing.T) {
	d := InspectMixinClasses([]checkerutils.MixinFile{{Data: `{"plugin":"example.Plugin"}`, Registered: true, Incomplete: true, Classes: []checkerutils.MixinClass{{Name: "Test.class", Side: "client", Bytes: clientRefClass()}}}})
	if len(d) != 1 || d[0].Status != "isolated" || !d[0].DynamicPlugin || !d[0].ClientEvidence || !d[0].ScanIncomplete || !d[0].Parsed {
		t.Fatalf("%+v", d)
	}
}

func TestCoverageCountsParsedClasses(t *testing.T) {
	mixins := []checkerutils.MixinFile{{Name: "test.json", Data: "{}", Registered: true, DeclaredClasses: 2, Incomplete: true, UnreadClasses: []string{"Missing.class"}, Classes: []checkerutils.MixinClass{{Name: "Found.class", Side: "common", Bytes: clientRefClass()}}}}
	coverage := InspectMixinCoverage(mixins, InspectMixinClasses(mixins))
	if len(coverage) != 1 || coverage[0].Declared != 2 || coverage[0].Read != 1 || coverage[0].Parsed != 1 || !coverage[0].Incomplete || len(coverage[0].UnreadClasses) != 1 {
		t.Fatalf("%+v", coverage)
	}
}
