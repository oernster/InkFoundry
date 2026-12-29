package web

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"inkfoundry/internal/domain"
)

const (
	// ReleaseServer answers what the latest release of a repository is.
	ReleaseServer = "api.github.com"
	latestAddress = "https://" + ReleaseServer + "/repos/%s/releases/latest"
	sumPrefix     = "sha256:"
	// maxAnswer bounds what is read of one release.
	maxAnswer = 4 << 20
)

// LatestAddress is where a repository's latest release is told, for a repository named owner/name.
func LatestAddress(repository string) string { return fmt.Sprintf(latestAddress, repository) }

// Published is what GitHub says of a release. The latest is never a draft.
type Published struct {
	Tag    string `json:"tag_name"`
	Page   string `json:"html_url"`
	Assets []struct {
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		Digest string `json:"digest"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

// Latest asks for a repository's latest release.
func Latest(ctx context.Context, client *Client, repository string) (Published, error) {
	text, err := client.Read(ctx, LatestAddress(repository), maxAnswer)
	if err != nil {
		return Published{}, err
	}
	var p Published
	if err := json.Unmarshal(text, &p); err != nil {
		return Published{}, fmt.Errorf("read the latest release of %s: %w", repository, err)
	}
	return p, nil
}

// Version is the release's, by its tag.
func (p Published) Version() string { return strings.TrimPrefix(p.Tag, "v") }

// File gives the release's file of that name, if it has one.
func (p Published) File(name string) (domain.File, bool) {
	for _, a := range p.Assets {
		if a.Name == name {
			return domain.File{URL: a.URL, SHA256: strings.TrimPrefix(a.Digest, sumPrefix), Size: a.Size}, true
		}
	}
	return domain.File{}, false
}

// Own is an InkFoundry's release, with the file it updates itself from when that is there.
func (p Published) Own(setup string) domain.Release {
	file, _ := p.File(setup)
	return domain.Release{Version: p.Version(), Page: p.Page, Setup: file}
}

// Releases tells of InkFoundry's own releases.
type Releases struct {
	Client     *Client
	Repository string
	// Setup is the name of the file InkFoundry updates itself from.
	Setup string
}

// Newest gives the latest.
func (r Releases) Newest(ctx context.Context) (domain.Release, error) {
	p, err := Latest(ctx, r.Client, r.Repository)
	if err != nil {
		return domain.Release{}, err
	}
	return p.Own(r.Setup), nil
}
