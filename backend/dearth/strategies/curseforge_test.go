package strategies

import (
	"dex/backend/dearth/types"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCurseForgeSideTags(t *testing.T) {
	for _, tt := range []struct {
		tags []string
		want types.SideVerdict
	}{
		{nil, types.VerdictServer}, {[]string{"Fabric", "1.21.1"}, types.VerdictServer},
		{[]string{"Client"}, types.VerdictClient}, {[]string{"Client", "Server"}, types.VerdictServer},
		{[]string{" server "}, types.VerdictServer},
	} {
		if got := curseForgeSideVerdict(tt.tags); got != tt.want {
			t.Fatalf("%v: got %v want %v", tt.tags, got, tt.want)
		}
	}
}

func TestFingerprintUsesExactFileNotLatest(t *testing.T) {
	data := []byte(`{"data":{"exactMatches":[{"file":{"id":12,"modId":34,"gameId":432,"fileFingerprint":56,"gameVersions":["Client"],"hashes":[{"algo":1,"value":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]},"latestFiles":[{"gameVersions":["Server"]}]}],"partialMatches":[{"file":{"fileFingerprint":78}}]}}`)
	matches, err := parseFingerprintMatches(data, []uint32{56, 78})
	if err != nil || len(matches) != 1 || matches[56].FileID != 12 || !hasClientOnly(matches[56].GameVersions) {
		t.Fatalf("%v %v", matches, err)
	}
	filter := NewCurseForgeFilter()
	filter.SetSharedFingerprints(matches)
	files := []types.FileInfo{{Filename: "first.jar", Murmur2: 56}, {Filename: "duplicate.jar", Murmur2: 56}, {Filename: "unmatched.jar", Murmur2: 78}}
	verdicts := filter.Verdicts(files)
	if len(verdicts) != 2 || verdicts["first.jar"] != types.VerdictClient || verdicts["duplicate.jar"] != types.VerdictClient {
		t.Fatalf("%v", verdicts)
	}
	mcmod := NewMcmodFilter()
	mcmod.SetSharedFingerprints(matches)
	if ids := mcmod.resolveProjectIds(files); len(ids) != 2 {
		t.Fatalf("%v", ids)
	}
}

func TestFingerprintDoesNotFallBackToLatest(t *testing.T) {
	data := []byte(`{"data":{"exactMatches":[{"file":{"id":1,"modId":2,"fileFingerprint":3},"latestFiles":[{"gameVersions":["Client"]}]}]}}`)
	matches, err := parseFingerprintMatches(data, []uint32{3})
	if err != nil || curseForgeSideVerdict(matches[3].GameVersions) != types.VerdictServer {
		t.Fatalf("%v %v", matches, err)
	}
	if _, err := parseFingerprintMatches([]byte(`{"error":"bad key"}`), []uint32{3}); err == nil {
		t.Fatal("accepted error response")
	}
}

func TestFingerprintRejectsAmbiguousAndUnrequested(t *testing.T) {
	data := []byte(`{"data":{"exactMatches":[{"file":{"id":1,"modId":2,"fileFingerprint":3}},{"file":{"id":4,"modId":5,"fileFingerprint":3}},{"file":{"id":6,"modId":7,"fileFingerprint":8}}]}}`)
	matches, err := parseFingerprintMatches(data, []uint32{3})
	if err != nil || len(matches) != 0 {
		t.Fatalf("%v %v", matches, err)
	}
}

func TestFingerprintUnauthorizedDoesNotRetry(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusUnauthorized) }))
	defer server.Close()
	client := newFingerprintClient()
	defer client.Close()
	if got := queryFingerprintBatch(client, server.URL, []uint32{1}); len(got) != 0 || calls != 1 {
		t.Fatalf("calls=%d result=%v", calls, got)
	}
}
