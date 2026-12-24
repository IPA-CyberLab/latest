package hashicorp

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"

	"go.uber.org/zap"

	ferrors "github.com/IPA-CyberLab/latest/pkg/fetch/internal/errors"
	"github.com/IPA-CyberLab/latest/pkg/fetch/internal/httpcli"
	"github.com/IPA-CyberLab/latest/pkg/parser"
	"github.com/IPA-CyberLab/latest/pkg/releases"
)

const HandlerName = "hashicorp"
const endpoint = "https://releases.hashicorp.com"

func getIndex(ctx context.Context, productName string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s/index.json", endpoint, productName)
	return httpcli.Get(ctx, url)
}

var Products = map[string]struct{}{
	"consul": {},
}

func Match(softwareId string) bool {
	_, ok := Products[softwareId]
	return ok
}

var reEnt = regexp.MustCompile(`\+ent`)

type rawBuild struct {
	URL string `json:"url"`
}

type rawRelease struct {
	Shasums          string     `json:"shasums"`
	ShasumsSignature string     `json:"shasums_signature"`
	Builds           []rawBuild `json:"builds"`
}

func Parse(softwareId string, jsonbs []byte) (releases.Releases, error) {
	l := zap.S()

	var index struct {
		Versions map[string]rawRelease `json:"versions"`
	}
	if err := json.Unmarshal(jsonbs, &index); err != nil {
		return nil, fmt.Errorf("Failed to parse response: %w", err)
	}

	rs := make(releases.Releases, 0, len(index.Versions))
	for versionStr, rawr := range index.Versions {
		if reEnt.MatchString(versionStr) {
			// FIXME[P3]: support +ent
			continue
		}

		ver, err := parser.ParseVersion(versionStr)
		if err != nil {
			l.Debugf("Failed to parse version: %s", versionStr)
			continue
		}

		assetURLs := make([]string, 0, len(rawr.Builds)+2)
		for _, filename := range []string{rawr.Shasums, rawr.ShasumsSignature} {
			if filename != "" {
				assetURLs = append(assetURLs, fmt.Sprintf("%s/%s/%s/%s", endpoint, softwareId, versionStr, filename))
			}
		}
		for _, b := range rawr.Builds {
			assetURLs = append(assetURLs, b.URL)
		}

		rs = append(rs, releases.Release{
			OriginalName: versionStr,
			Version:      ver,
			AssetURLs:    assetURLs,
		})
	}

	sort.Slice(rs, func(i, j int) bool {
		if c := rs[i].Version.Compare(rs[j].Version); c != 0 {
			return c > 0
		}
		// Map iteration order is random: keep equal versions deterministic.
		return rs[i].OriginalName > rs[j].OriginalName
	})

	return rs, nil
}

func Fetch(ctx context.Context, softwareId string) (releases.Releases, error) {
	if !Match(softwareId) {
		return nil, ferrors.ErrSoftwareIdParseFailed{
			Input:       softwareId,
			HandlerName: HandlerName,
			Err:         nil,
		}
	}

	bs, err := getIndex(ctx, softwareId)
	if err != nil {
		return nil, err
	}

	return Parse(softwareId, bs)
}
