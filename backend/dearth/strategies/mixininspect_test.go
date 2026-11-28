package strategies

import (
	"dex/backend/dearth/types"
	"testing"
)

func TestInspectClassTargets(t *testing.T) {
	data := targetFixture()
	details := InspectMixinClasses([]types.MixinFile{{Name: "test.json", Data: "{}", Registered: true, Environment: "common", Classes: []types.MixinClass{{Name: "example/Test.class", Side: "common", Bytes: data}}}})
	if len(details) != 1 || len(details[0].Targets) != 4 || !details[0].RemapDisabled || details[0].Status != "risk" {
		t.Fatalf("%+v", details)
	}
}
func TestInspectClientClassReference(t *testing.T) {
	d := InspectMixinClasses([]types.MixinFile{{Data: "{}", Registered: true, Classes: []types.MixinClass{{Name: "test.class", Side: "client", Bytes: clientRefClass()}}}})
	if len(d) != 1 || len(d[0].ClientReferences) == 0 || d[0].Status != "isolated" {
		t.Fatalf("%+v", d)
	}
}

func TestInspectionPreservesIndependentEvidence(t *testing.T) {
	d := InspectMixinClasses([]types.MixinFile{{Data: `{"plugin":"example.Plugin"}`, Registered: true, Incomplete: true, Classes: []types.MixinClass{{Name: "Test.class", Side: "client", Bytes: clientRefClass()}}}})
	if len(d) != 1 || d[0].Status != "isolated" || !d[0].DynamicPlugin || !d[0].ClientEvidence || !d[0].ScanIncomplete || !d[0].Parsed {
		t.Fatalf("%+v", d)
	}
}

func TestDescriptorClientEvidence(t *testing.T) {
	info := &mixinClassInfo{}
	addDescriptorReferences(info, "([Lnet/minecraft/client/Minecraft;I)Lnet/minecraft/client/gui/Gui;")
	if !info.referencesClient || len(info.clientReferences) != 2 {
		t.Fatalf("%+v", info)
	}
}

func TestCoverageCountsParsedClasses(t *testing.T) {
	mixins := []types.MixinFile{{Name: "test.json", Data: "{}", Registered: true, DeclaredClasses: 2, Incomplete: true, UnreadClasses: []string{"Missing.class"}, Classes: []types.MixinClass{{Name: "Found.class", Side: "common", Bytes: clientRefClass()}}}}
	coverage := InspectMixinCoverage(mixins, InspectMixinClasses(mixins))
	if len(coverage) != 1 || coverage[0].Declared != 2 || coverage[0].Read != 1 || coverage[0].Parsed != 1 || !coverage[0].Incomplete || len(coverage[0].UnreadClasses) != 1 {
		t.Fatalf("%+v", coverage)
	}
}
