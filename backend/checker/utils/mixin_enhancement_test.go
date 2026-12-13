package utils

import (
	"testing"
)

func TestMixinNeoForgeAndQuiltRegistration(t *testing.T) {
	for _, metadata := range []struct{ name, data string }{
		{"META-INF/neoforge.mods.toml", "[[mixins]]\nconfig='arbitrary.json'\n"},
		{"quilt.mod.json", `{"mixin":["arbitrary.json"]}`},
	} {
		t.Run(metadata.name, func(t *testing.T) {
			files := extractMixins(mixinTestJar(t, map[string][]byte{metadata.name: []byte(metadata.data), "arbitrary.json": []byte(`{"mixins":["Example"]}`), "Example.class": mixinTestClass()}))
			if len(files) != 1 || !files[0].Registered || files[0].DeclaredClasses != 1 {
				t.Fatalf("%+v", files)
			}
		})
	}
}

func TestMixinCoverageRetainsMissingNames(t *testing.T) {
	files := extractMixins(mixinTestJar(t, map[string][]byte{"fabric.mod.json": []byte(`{"mixins":["test.json"]}`), "test.json": []byte(`{"mixins":["Found","Missing"]}`), "Found.class": mixinTestClass()}))
	if len(files) != 1 || files[0].DeclaredClasses != 2 || len(files[0].Classes) != 1 || !files[0].Incomplete || len(files[0].UnreadClasses) != 1 {
		t.Fatalf("%+v", files)
	}
}

func TestDeclaredNestedMixinJar(t *testing.T) {
	child := mixinTestJar(t, map[string][]byte{"fabric.mod.json": []byte(`{"mixins":["nested.json"]}`), "nested.json": []byte(`{"mixins":["Found"]}`), "Found.class": mixinTestClass()})
	parent := mixinTestJar(t, map[string][]byte{"fabric.mod.json": []byte(`{"jars":[{"file":"META-INF/jars/child.jar"}]}`), "META-INF/jars/child.jar": child})
	files := extractMixins(parent)
	if len(files) != 1 || files[0].Name != "META-INF/jars/child.jar!nested.json" || !files[0].Registered || len(files[0].Classes) != 1 {
		t.Fatalf("%+v", files)
	}
}
