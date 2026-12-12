package docker

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMatchesRepoDigest(t *testing.T) {
	const digest = "sha256:example"
	for _, tc := range []struct {
		name   string
		digest string
		repos  []string
		want   bool
	}{
		{"matching", digest, []string{"repo@" + digest}, true},
		{"malformed before match", digest, []string{"bad", "repo@" + digest}, true},
		{"missing separator", digest, []string{"bad"}, false},
		{"empty repository", digest, []string{"@" + digest}, false},
		{"empty digest", "", []string{"repo@"}, false},
		{"different digest", digest, []string{"repo@sha256:other"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchesRepoDigest(tc.digest, tc.repos); got != tc.want {
				t.Fatalf("matchesRepoDigest = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGetDigestInvalidURL(t *testing.T) {
	if _, err := GetDigest("://invalid", "Bearer test"); err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestGetDigestRejectsUntrustedTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("untrusted TLS server must not receive the request")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	if _, err := GetDigest(server.URL, "Bearer test"); err == nil {
		t.Fatal("expected certificate verification error")
	}
}

func TestGetDigestLocalHTTP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("method = %s, want HEAD", r.Method)
		}
		w.Header().Set(ContentDigestHeader, "sha256:example")
	}))
	defer server.Close()
	digest, err := GetDigest(server.URL, "Bearer test")
	if err != nil || digest != "sha256:example" {
		t.Fatalf("GetDigest = %q, %v", digest, err)
	}
}
