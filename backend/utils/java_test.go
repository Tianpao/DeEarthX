package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestParseJavaMajor(t *testing.T) {
	for _, tt := range []struct {
		output string
		want   int
	}{
		{`java version "1.8.0_401"`, 8},
		{`openjdk version "17.0.12" 2024-07-16`, 17},
		{`java version "21.0.2" 2024-01-16 LTS`, 21},
		{`openjdk version "25-ea"`, 25},
		{`openjdk version "26"`, 26},
	} {
		t.Run(tt.output, func(t *testing.T) {
			got, err := parseJavaMajor(tt.output)
			if err != nil || got != tt.want {
				t.Fatalf("parseJavaMajor() = %d, %v; want %d", got, err, tt.want)
			}
		})
	}
	for _, output := range []string{"", "not Java", `java version "invalid"`} {
		if _, err := parseJavaMajor(output); err == nil {
			t.Errorf("expected error for %q", output)
		}
	}
}

func TestFindJavaSearchOrderAndMinimum(t *testing.T) {
	base := t.TempDir()
	pathJava := filepath.Join(base, "path", "java.exe")
	secondPathJava := filepath.Join(base, "second-path", "java.exe")
	programRoot := filepath.Join(base, "Program Files", "Java")
	programJava := filepath.Join(programRoot, "jdk-17", "bin", "java.exe")
	runtimeRoot := filepath.Join(base, ".minecraft", "runtime")
	runtimeJava := filepath.Join(runtimeRoot, "java-runtime-gamma", "windows-x64", "java-runtime-gamma", "bin", "java.exe")
	for _, path := range []string{programJava, runtimeJava} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name     string
		versions map[string]int
		minimum  int
		want     string
	}{
		{"PATH preferred", map[string]int{pathJava: 17, programJava: 21, runtimeJava: 25}, 17, pathJava},
		{"check all PATH entries", map[string]int{pathJava: 8, secondPathJava: 21, programJava: 17}, 17, secondPathJava},
		{"old PATH falls back to Program Files", map[string]int{pathJava: 8, programJava: 17, runtimeJava: 21}, 17, programJava},
		{"nested Minecraft runtime", map[string]int{pathJava: 8, programJava: 11, runtimeJava: 21}, 17, runtimeJava},
		{"only old Java rejected", map[string]int{pathJava: 8, programJava: 11, runtimeJava: 16}, 17, ""},
		{"no Java", map[string]int{}, 17, ""},
		{"minimum 1 accepts Java 8", map[string]int{pathJava: 8, programJava: 17}, 1, pathJava},
	} {
		t.Run(tt.name, func(t *testing.T) {
			probe := func(path string) (int, error) {
				if version, ok := tt.versions[path]; ok {
					return version, nil
				}
				return 0, fmt.Errorf("missing or broken Java")
			}
			got, err := findJava([]string{pathJava, secondPathJava}, []string{filepath.Join(base, "missing"), programRoot, runtimeRoot}, "java.exe", tt.minimum, probe)
			if got != tt.want || (err != nil) != (tt.want == "") {
				t.Fatalf("findJava() = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
