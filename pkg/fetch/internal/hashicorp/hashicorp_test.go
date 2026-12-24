package hashicorp_test

import (
	"testing"

	"github.com/blang/semver/v4"
	"github.com/google/go-cmp/cmp"

	"github.com/IPA-CyberLab/latest/pkg/fetch/internal/hashicorp"
	"github.com/IPA-CyberLab/latest/pkg/releases"
)

func TestParse(t *testing.T) {
	const input = `{
		"name": "consul",
		"versions": {
			"0.1.0": {"name": "consul", "version": "0.1.0", "builds": null},
			"2.1.1+ent": {"name": "consul", "version": "2.1.1+ent", "builds": []},
			"2.1.1": {
				"name": "consul",
				"version": "2.1.1",
				"shasums": "consul_2.1.1_SHA256SUMS",
				"shasums_signature": "consul_2.1.1_SHA256SUMS.sig",
				"builds": [{
					"os": "darwin",
					"arch": "arm64",
					"filename": "consul_2.1.1_darwin_arm64.zip",
					"url": "https://releases.hashicorp.com/consul/2.1.1/consul_2.1.1_darwin_arm64.zip"
				}]
			}
		}
	}`
	expected := releases.Releases{
		{
			OriginalName: "2.1.1",
			Version:      semver.MustParse("2.1.1"),
			AssetURLs: []string{
				"https://releases.hashicorp.com/consul/2.1.1/consul_2.1.1_SHA256SUMS",
				"https://releases.hashicorp.com/consul/2.1.1/consul_2.1.1_SHA256SUMS.sig",
				"https://releases.hashicorp.com/consul/2.1.1/consul_2.1.1_darwin_arm64.zip",
			},
		},
		{
			OriginalName: "0.1.0",
			Version:      semver.MustParse("0.1.0"),
			AssetURLs:    []string{},
		},
	}

	rs, err := hashicorp.Parse("consul", []byte(input))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if diffstr := cmp.Diff(expected, rs); diffstr != "" {
		t.Errorf("Unexpected diff: %s", diffstr)
	}
}
