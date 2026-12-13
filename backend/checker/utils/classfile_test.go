package utils

import "testing"

func TestDescriptorClientEvidence(t *testing.T) {
	info := &MixinClassInfo{}
	addDescriptorReferences(info, "([Lnet/minecraft/client/Minecraft;I)Lnet/minecraft/client/gui/Gui;")
	if !info.ReferencesClient || len(info.ClientReferences) != 2 {
		t.Fatalf("%+v", info)
	}
}
