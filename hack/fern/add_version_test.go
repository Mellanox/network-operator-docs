/*
2026 NVIDIA CORPORATION & AFFILIATES

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"reflect"
	"strings"
	"testing"
)

var (
	shaA = strings.Repeat("a", 40)
	shaB = strings.Repeat("b", 40)
	shaC = strings.Repeat("c", 40)
)

const varsSource = `# comment above the variables, dropped from the copy
vars:
  network_operator_version: "v27.1.0"
  nic_configuration_operator_version: "v1.2.3"
`

// A docs.yml like the real one: comments, instances, profiles, versions.
const docsHead = `# Fern docs configuration.
instances:
  - url: example.docs.buildwithfern.com/networking/network-operator
    custom-domain: docs.example.com/networking/network-operator

profiles:
  default:
    vars: ../docs/common/vars.yml
  v24_4_0:
    vars: ./vars/v24.4.0.yml
  v26_10_0:
    vars: ./vars/v26.10.0.yml

versions:
  # Display names are written out.
`

const pinnedPlain = `  - display-name: "v26.10.0"
    ref: 0079309faed7c24ddae9e673a9416b76412e4835
    slug: v26.10.0
    profile: v26_10_0
  - display-name: "24.4.0"
    slug: v24.4.0
    ref: 78b7a7c3c0abce048528c27c3ff44a56d9a08bc2
    profile: v24_4_0
`

const pinnedStable = `  - display-name: "v26.10.0"
    ref: 0079309faed7c24ddae9e673a9416b76412e4835
    slug: v26.10.0
    availability: stable
    profile: v26_10_0
  - display-name: "24.4.0"
    slug: v24.4.0
    ref: 78b7a7c3c0abce048528c27c3ff44a56d9a08bc2
    availability: stable
    profile: v24_4_0
`

const devEntry = `  - display-name: "dev"
    path: ../docs/index.yml
    slug: latest
    availability: beta
    profile: default
`

// The unreleased docs entry can come first or last; it must never move.
var layouts = []struct {
	name     string
	docs     string
	devFirst bool
}{
	{"dev last", docsHead + pinnedPlain + devEntry, false},
	{"dev first", docsHead + devEntry + pinnedStable, true},
}

func entry(display, sha, slug, availability, profile string) string {
	block := "  - display-name: \"" + display + "\"\n    ref: " + sha + "\n    slug: " + slug + "\n"
	if availability != "" {
		block += "    availability: " + availability + "\n"
	}
	return block + "    profile: " + profile
}

// parsed is docs.yml split into the parts the tests compare.
type parsed struct {
	head           string   // everything before "profiles:"
	profileText    string   // the profiles section
	profiles       []string // profile names, in order
	versionsHeader string   // lines between "versions:" and the first entry
	order          []string // entry slugs, in file order
	blocks         map[string]string
	pinned         []string // slugs of the entries that have a ref, in order
}

func parseDocs(t *testing.T, docs string) parsed {
	t.Helper()
	if !strings.HasSuffix(docs, "\n") || strings.HasSuffix(docs, "\n\n") {
		t.Errorf("docs.yml must end with exactly one newline")
	}
	lines := strings.Split(strings.TrimRight(docs, "\n"), "\n")
	pi, vi := -1, -1
	for i, line := range lines {
		switch line {
		case "profiles:":
			pi = i
		case "versions:":
			vi = i
		}
	}
	if pi < 0 || vi < pi {
		t.Fatalf("docs.yml has no profiles: and versions: sections:\n%s", docs)
	}
	p := parsed{
		head:        strings.Join(lines[:pi], "\n"),
		profileText: strings.TrimRight(strings.Join(lines[pi:vi], "\n"), "\n"),
		blocks:      map[string]string{},
	}
	seen := map[string]bool{}
	for _, line := range lines[pi+1 : vi] {
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") && strings.HasSuffix(line, ":") {
			name := strings.TrimSuffix(strings.TrimSpace(line), ":")
			if seen[name] {
				t.Errorf("profile %s is defined twice", name)
			}
			seen[name] = true
			p.profiles = append(p.profiles, name)
		}
	}

	var header []string
	var entries [][]string
	for _, line := range lines[vi+1:] {
		if strings.HasPrefix(line, "  - display-name:") {
			entries = append(entries, nil)
		}
		if len(entries) == 0 {
			header = append(header, line)
			continue
		}
		entries[len(entries)-1] = append(entries[len(entries)-1], line)
	}
	p.versionsHeader = strings.Join(header, "\n")
	for _, e := range entries {
		slug := ""
		for _, line := range e {
			if strings.HasPrefix(strings.TrimSpace(line), "slug: ") {
				slug = strings.TrimPrefix(strings.TrimSpace(line), "slug: ")
			}
		}
		if slug == "" {
			t.Fatalf("entry without a slug: %v", e)
		}
		if _, dup := p.blocks[slug]; dup {
			t.Errorf("slug %s appears in two entries", slug)
		}
		block := strings.TrimRight(strings.Join(e, "\n"), "\n")
		p.order = append(p.order, slug)
		p.blocks[slug] = block
		if strings.Contains(block, "\n    ref: ") {
			p.pinned = append(p.pinned, slug)
		}
	}
	return p
}

// checkInvariants verifies what must hold after every run, whatever the release:
// everything unrelated to the release is exactly as it was.
func checkInvariants(t *testing.T, before, after string, r release) {
	t.Helper()
	b, a := parseDocs(t, before), parseDocs(t, after)

	if a.head != b.head {
		t.Errorf("the part before profiles changed:\n--- before\n%s\n--- after\n%s", b.head, a.head)
	}
	if a.versionsHeader != b.versionsHeader {
		t.Errorf("the comments above the versions changed:\n--- before\n%s\n--- after\n%s", b.versionsHeader, a.versionsHeader)
	}
	if !strings.HasPrefix(a.profileText, b.profileText) {
		t.Errorf("existing profiles changed:\n--- before\n%s\n--- after\n%s", b.profileText, a.profileText)
	}
	for slug, block := range b.blocks {
		if slug == r.base {
			continue
		}
		if a.blocks[slug] != block {
			t.Errorf("unrelated entry %s changed:\n--- before\n%s\n--- after\n%s", slug, block, a.blocks[slug])
		}
	}
	if _, ok := a.blocks[r.base]; !ok {
		t.Errorf("no entry for %s after pinning %s", r.base, r.tag)
	}

	// The entries without a ref (the unreleased docs entry) keep their order. The
	// pinned entries are sorted on every run, so they may move, for example a
	// pre-release that becomes GA, or a beta-first list that is put right; their
	// order is checked below.
	unpinned := func(p parsed) []string {
		pinned := map[string]bool{}
		for _, slug := range p.pinned {
			pinned[slug] = true
		}
		var out []string
		for _, slug := range p.order {
			if !pinned[slug] {
				out = append(out, slug)
			}
		}
		return out
	}
	if want, got := unpinned(b), unpinned(a); !reflect.DeepEqual(want, got) {
		t.Errorf("the entries without a ref were reordered: before %v, after %v", b.order, a.order)
	}
	// Pinned entries: the GA versions first, then the pre-releases, each group
	// newest first. So the first entry is the newest GA, unless there is no GA.
	var last semver
	lastBeta := false
	for i, slug := range a.pinned {
		v, ok := parseVersion(slug)
		if !ok {
			t.Fatalf("pinned entry with slug %q is not a version", slug)
		}
		beta := strings.Contains(a.blocks[slug], "\n    availability: beta")
		if i > 0 {
			if lastBeta && !beta {
				t.Errorf("a GA entry comes after a pre-release: %v", a.pinned)
			}
			if lastBeta == beta && !v.less(last) {
				t.Errorf("pinned versions are not newest first within their group: %v", a.pinned)
			}
		}
		last, lastBeta = v, beta
	}
}

type step struct {
	tag, sha string
}

// run pins the steps in order, checks the invariants after each, and returns the
// last result. The error of the final step is returned instead of failing the test.
func run(t *testing.T, docs string, steps []step) (string, result, error) {
	t.Helper()
	var res result
	for _, s := range steps {
		r, ok := parseTag(s.tag)
		if !ok {
			t.Fatalf("bad tag in the test: %q", s.tag)
		}
		next, err := pin(docs, varsSource, r, s.sha)
		if err != nil {
			return docs, result{}, err
		}
		checkInvariants(t, docs, next.docs, r)
		wantHeader := "# Variables for the pinned " + r.base + " version, read through the `" + r.profile + "` profile in"
		if !strings.HasPrefix(next.vars, wantHeader) || !strings.Contains(next.vars, "tag "+r.tag+")") {
			t.Errorf("vars header for %s:\n%s", r.tag, next.vars)
		}
		if !strings.HasSuffix(next.vars, "vars:\n  network_operator_version: \"v27.1.0\"\n  nic_configuration_operator_version: \"v1.2.3\"\n") {
			t.Errorf("the vars were not copied unchanged:\n%s", next.vars)
		}
		docs, res = next.docs, next
	}
	return docs, res, nil
}

func TestPin(t *testing.T) {
	tests := []struct {
		name         string
		steps        []step
		wantPinned   []string          // pinned slugs, newest first
		wantBlocks   map[string]string // exact entries after the last step
		wantProfiles []string          // profiles added, in order
		wantErr      string            // the last step must fail with this
	}{
		{
			name:       "new GA release goes above the older ones",
			steps:      []step{{"v27.1.0", shaA}},
			wantPinned: []string{"v27.1.0", "v26.10.0", "v24.4.0"},
			wantBlocks: map[string]string{
				"v27.1.0": entry("v27.1.0", shaA, "v27.1.0", "", "v27_1_0"),
			},
			wantProfiles: []string{"v27_1_0"},
		},
		{
			name:       "backfilled release goes between newer and older",
			steps:      []step{{"v25.10.0", shaA}},
			wantPinned: []string{"v26.10.0", "v25.10.0", "v24.4.0"},
			wantBlocks: map[string]string{
				"v25.10.0": entry("v25.10.0", shaA, "v25.10.0", "", "v25_10_0"),
			},
			wantProfiles: []string{"v25_10_0"},
		},
		{
			name:       "backfilled release older than all goes last",
			steps:      []step{{"v23.10.0", shaA}},
			wantPinned: []string{"v26.10.0", "v24.4.0", "v23.10.0"},
			wantBlocks: map[string]string{
				"v23.10.0": entry("v23.10.0", shaA, "v23.10.0", "", "v23_10_0"),
			},
			wantProfiles: []string{"v23_10_0"},
		},
		{
			name:       "versions are compared as numbers, not text",
			steps:      []step{{"v26.9.0", shaA}},
			wantPinned: []string{"v26.10.0", "v26.9.0", "v24.4.0"},
			wantBlocks: map[string]string{
				"v26.9.0": entry("v26.9.0", shaA, "v26.9.0", "", "v26_9_0"),
			},
			wantProfiles: []string{"v26_9_0"},
		},
		{
			name:       "pre-release goes after the GA versions, not first",
			steps:      []step{{"v27.2.0-rc.1", shaA}},
			wantPinned: []string{"v26.10.0", "v24.4.0", "v27.2.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0-rc.1", shaA, "v27.2.0", "beta", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0"},
		},
		{
			name:       "second pre-release updates the same entry",
			steps:      []step{{"v27.2.0-rc.1", shaA}, {"v27.2.0-rc.2", shaB}},
			wantPinned: []string{"v26.10.0", "v24.4.0", "v27.2.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0-rc.2", shaB, "v27.2.0", "beta", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0"},
		},
		{
			name:       "GA after pre-releases drops beta and keeps one entry",
			steps:      []step{{"v27.2.0-rc.1", shaA}, {"v27.2.0-rc.2", shaB}, {"v27.2.0", shaC}},
			wantPinned: []string{"v27.2.0", "v26.10.0", "v24.4.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0", shaC, "v27.2.0", "", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0"},
		},
		{
			name:       "GA without a pre-release is a plain entry",
			steps:      []step{{"v27.2.0", shaA}},
			wantPinned: []string{"v27.2.0", "v26.10.0", "v24.4.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0", shaA, "v27.2.0", "", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0"},
		},
		{
			name:       "newer pre-release replaces an older one",
			steps:      []step{{"v27.2.0-rc.9", shaA}, {"v27.2.0-rc.10", shaB}},
			wantPinned: []string{"v26.10.0", "v24.4.0", "v27.2.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0-rc.10", shaB, "v27.2.0", "beta", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0"},
		},
		{
			name:       "rc replaces beta",
			steps:      []step{{"v27.2.0-beta.3", shaA}, {"v27.2.0-rc.1", shaB}},
			wantPinned: []string{"v26.10.0", "v24.4.0", "v27.2.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0-rc.1", shaB, "v27.2.0", "beta", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0"},
		},
		{
			name:       "GA patch of an older line lands next to its line, not first",
			steps:      []step{{"v24.4.1", shaA}},
			wantPinned: []string{"v26.10.0", "v24.4.1", "v24.4.0"},
			wantBlocks: map[string]string{
				"v24.4.1": entry("v24.4.1", shaA, "v24.4.1", "", "v24_4_1"),
			},
			wantProfiles: []string{"v24_4_1"},
		},
		{
			name:       "GA of an older line does not take the default from a newer GA",
			steps:      []step{{"v27.2.0-rc.1", shaA}, {"v25.10.1", shaB}},
			wantPinned: []string{"v26.10.0", "v25.10.1", "v24.4.0", "v27.2.0"},
			wantBlocks: map[string]string{
				"v25.10.1": entry("v25.10.1", shaB, "v25.10.1", "", "v25_10_1"),
				"v27.2.0":  entry("v27.2.0-rc.1", shaA, "v27.2.0", "beta", "v27_2_0"),
			},
			wantProfiles: []string{"v27_2_0", "v25_10_1"},
		},
		{
			name:         "pre-releases of several versions are newest first after the GA versions",
			steps:        []step{{"v27.2.0-rc.1", shaA}, {"v27.3.0-rc.1", shaB}, {"v26.11.0-rc.1", shaC}},
			wantPinned:   []string{"v26.10.0", "v24.4.0", "v27.3.0", "v27.2.0", "v26.11.0"},
			wantProfiles: []string{"v27_2_0", "v27_3_0", "v26_11_0"},
		},
		{
			name:       "GA after a pre-release moves up to the first entry",
			steps:      []step{{"v27.2.0-rc.1", shaA}, {"v28.1.0-rc.1", shaB}, {"v27.2.0", shaC}},
			wantPinned: []string{"v27.2.0", "v26.10.0", "v24.4.0", "v28.1.0"},
			wantBlocks: map[string]string{
				"v27.2.0": entry("v27.2.0", shaC, "v27.2.0", "", "v27_2_0"),
				"v28.1.0": entry("v28.1.0-rc.1", shaB, "v28.1.0", "beta", "v28_1_0"),
			},
			wantProfiles: []string{"v27_2_0", "v28_1_0"},
		},
		{
			name:    "older pre-release after a newer one is rejected",
			steps:   []step{{"v27.2.0-rc.2", shaB}, {"v27.2.0-rc.1", shaA}},
			wantErr: "older than v27.2.0-rc.2",
		},
		{
			name:    "numbers in the suffix compare as numbers: rc.9 after rc.10 is rejected",
			steps:   []step{{"v27.2.0-rc.10", shaB}, {"v27.2.0-rc.9", shaA}},
			wantErr: "older than v27.2.0-rc.10",
		},
		{
			name:    "beta after rc is rejected",
			steps:   []step{{"v27.2.0-rc.1", shaB}, {"v27.2.0-beta.5", shaA}},
			wantErr: "older than v27.2.0-rc.1",
		},
		{
			name:    "rc after rc.1 is rejected (a shorter suffix is lower)",
			steps:   []step{{"v27.2.0-rc.1", shaB}, {"v27.2.0-rc", shaA}},
			wantErr: "older than v27.2.0-rc.1",
		},
		{
			name:    "pre-release after GA is rejected",
			steps:   []step{{"v27.2.0", shaA}, {"v27.2.0-rc.3", shaB}},
			wantErr: "already pinned as GA",
		},
		{
			name:    "pre-release of a release that was already in the file is rejected",
			steps:   []step{{"v26.10.0-rc.1", shaA}},
			wantErr: "already pinned as GA",
		},
		{
			name:    "older GA display name without a prefix is also GA",
			steps:   []step{{"v24.4.0-rc.1", shaA}},
			wantErr: "already pinned as GA",
		},
	}

	for _, layout := range layouts {
		for _, tt := range tests {
			t.Run(layout.name+"/"+tt.name, func(t *testing.T) {
				docs, res, err := run(t, layout.docs, tt.steps)
				if tt.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
						t.Fatalf("want an error containing %q, got %v", tt.wantErr, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				_ = res

				got := parseDocs(t, docs)
				if !reflect.DeepEqual(got.pinned, tt.wantPinned) {
					t.Errorf("pinned order: got %v, want %v", got.pinned, tt.wantPinned)
				}
				// The unreleased docs entry keeps its place at the top or the bottom.
				wantOrder := append([]string{}, tt.wantPinned...)
				if layout.devFirst {
					wantOrder = append([]string{"latest"}, wantOrder...)
				} else {
					wantOrder = append(wantOrder, "latest")
				}
				if !reflect.DeepEqual(got.order, wantOrder) {
					t.Errorf("entry order: got %v, want %v", got.order, wantOrder)
				}
				for slug, want := range tt.wantBlocks {
					if got.blocks[slug] != want {
						t.Errorf("entry %s:\n--- got\n%s\n--- want\n%s", slug, got.blocks[slug], want)
					}
				}
				wantProfiles := append([]string{"default", "v24_4_0", "v26_10_0"}, tt.wantProfiles...)
				if !reflect.DeepEqual(got.profiles, wantProfiles) {
					t.Errorf("profiles: got %v, want %v", got.profiles, wantProfiles)
				}
				// The profile points at the vars file of the base version.
				last, _ := parseTag(tt.steps[len(tt.steps)-1].tag)
				if want := "  " + last.profile + ":\n    vars: ./vars/" + last.base + ".yml"; !strings.Contains(got.profileText, want) {
					t.Errorf("profile for %s is missing or wrong:\n%s", last.base, got.profileText)
				}
			})
		}
	}
}

// A file written before the GA-first rule has a pre-release first. Any run puts it
// right, even for an unrelated release: the pre-release moves below the GA
// versions, and the unreleased docs entry stays where it was.
func TestBetaFirstListIsRepaired(t *testing.T) {
	betaEntry := entry("v26.11.0-rc.1", shaA, "v26.11.0", "beta", "v26_11_0") + "\n"
	for _, layout := range []struct {
		name, docs string
		want       []string
	}{
		{"dev last", docsHead + betaEntry + pinnedPlain + devEntry, []string{"v26.10.0", "v24.4.0", "v26.11.0", "latest"}},
		{"dev first", docsHead + devEntry + betaEntry + pinnedStable, []string{"latest", "v26.10.0", "v24.4.0", "v26.11.0"}},
	} {
		t.Run(layout.name, func(t *testing.T) {
			// Pin an unrelated release that does not change the first entry.
			docs, _, err := run(t, layout.docs, []step{{"v24.4.0", shaB}})
			if err != nil {
				t.Fatal(err)
			}
			got := parseDocs(t, docs)
			if !reflect.DeepEqual(got.order, layout.want) {
				t.Errorf("entry order: got %v, want %v", got.order, layout.want)
			}
			if want := entry("v26.11.0-rc.1", shaA, "v26.11.0", "beta", "v26_11_0"); got.blocks["v26.11.0"] != want {
				t.Errorf("the pre-release entry changed:\n%s", got.blocks["v26.11.0"])
			}
		})
	}
}

// A stale pre-release is refused before anything is replaced: the run returns no
// text to write, so neither docs.yml nor the vars file is touched.
func TestStalePreReleaseReplacesNothing(t *testing.T) {
	for _, layout := range layouts {
		t.Run(layout.name, func(t *testing.T) {
			newer, _ := parseTag("v27.2.0-rc.2")
			first, err := pin(layout.docs, varsSource, newer, shaB)
			if err != nil {
				t.Fatal(err)
			}
			older, _ := parseTag("v27.2.0-rc.1")
			res, err := pin(first.docs, varsSource, older, shaA)
			if err == nil {
				t.Fatalf("pinning %s over %s must fail", older.tag, newer.tag)
			}
			if res != (result{}) {
				t.Errorf("a refused run returned text to write: %+v", res)
			}
			// The entry still holds the newer tag and commit.
			got := parseDocs(t, first.docs).blocks["v27.2.0"]
			if want := entry("v27.2.0-rc.2", shaB, "v27.2.0", "beta", "v27_2_0"); got != want {
				t.Errorf("entry changed:\n%s", got)
			}
			// Re-running the same newer tag is still allowed.
			if _, err := pin(first.docs, varsSource, newer, shaB); err != nil {
				t.Errorf("refreshing the same pre-release failed: %v", err)
			}
		})
	}
}

// When the order cannot be told, the run is refused instead of guessing.
func TestPreReleaseOverUnreadableName(t *testing.T) {
	tests := []struct{ name, display string }{
		{"free text with a hyphen", "27.2.0 - beta"},
		{"another version", "v27.3.0-rc.1"},
		{"suffix of a different shape", "v27.2.0-"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs := docsHead + `  - display-name: "` + tt.display + `"
    ref: ` + shaA + `
    slug: v27.2.0
    availability: beta
    profile: v27_2_0
` + devEntry
			r, _ := parseTag("v27.2.0-rc.2")
			if _, err := pin(docs, varsSource, r, shaB); err == nil || !strings.Contains(err.Error(), "cannot be compared") {
				t.Fatalf("want a cannot-be-compared error, got %v", err)
			}
		})
	}
}

// The order of the SemVer 2.0 spec, section 11, plus the cases that matter here.
func TestComparePrerelease(t *testing.T) {
	ordered := []string{"alpha", "alpha.1", "alpha.beta", "beta", "beta.2", "beta.11", "rc.1", "rc.2", "rc.10", "rc.10.1"}
	for i := range ordered {
		for j := range ordered {
			want := 0
			switch {
			case i < j:
				want = -1
			case i > j:
				want = 1
			}
			if got := comparePrerelease(ordered[i], ordered[j]); got != want {
				t.Errorf("comparePrerelease(%q, %q) = %d, want %d", ordered[i], ordered[j], got, want)
			}
		}
	}
	extra := []struct {
		a, b string
		want int
	}{
		{"rc.01", "rc.1", 0},
		{"rc.2", "rc.02", 0},
		{"rc.99999999999999999999999", "rc.100000000000000000000000", -1},
		{"1", "alpha", -1},
		// Empty identifiers (a trailing or doubled dot) are text, and a longer suffix
		// is higher; the tag pattern allows them, so the order must stay defined.
		{"rc.", "rc", 1},
		{"rc", "rc.", -1},
		{"rc..1", "rc.", 1},
		{"rc.", "rc.", 0},
		{"", "", 0},
		// "1-hotfix" is one identifier made of text, and text is higher than any number.
		{"rc.1-hotfix", "rc.1", 1},
		{"rc.1-hotfix", "rc.2", 1},
		{"rc.1-hotfix", "rc.1-rc", -1},
	}
	for _, tt := range extra {
		if got := comparePrerelease(tt.a, tt.b); got != tt.want {
			t.Errorf("comparePrerelease(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

// Running the same release again changes nothing.
func TestPinIsIdempotent(t *testing.T) {
	for _, layout := range layouts {
		for _, tag := range []string{"v27.1.0", "v27.2.0-rc.1", "v26.10.0", "v25.10.0"} {
			t.Run(layout.name+"/"+tag, func(t *testing.T) {
				r, _ := parseTag(tag)
				first, err := pin(layout.docs, varsSource, r, shaA)
				if err != nil {
					t.Fatal(err)
				}
				second, err := pin(first.docs, varsSource, r, shaA)
				if err != nil {
					t.Fatal(err)
				}
				if second.docs != first.docs || second.vars != first.vars {
					t.Errorf("a second run changed the result:\n--- first\n%s\n--- second\n%s", first.docs, second.docs)
				}
				if second.profileAdded {
					t.Errorf("a second run added the profile again")
				}
				if second.state != "updated" {
					t.Errorf("a second run reported %q, want updated", second.state)
				}
			})
		}
	}
}

// Re-pinning a release that is already in the file moves its ref and nothing else.
func TestRefreshChangesOnlyTheRef(t *testing.T) {
	for _, layout := range layouts {
		t.Run(layout.name, func(t *testing.T) {
			r, _ := parseTag("v26.10.0")
			res, err := pin(layout.docs, varsSource, r, shaB)
			if err != nil {
				t.Fatal(err)
			}
			before := strings.Split(layout.docs, "\n")
			after := strings.Split(res.docs, "\n")
			if len(before) != len(after) {
				t.Fatalf("line count changed from %d to %d:\n%s", len(before), len(after), res.docs)
			}
			var changed []string
			for i := range before {
				if before[i] != after[i] {
					changed = append(changed, after[i])
				}
			}
			if want := []string{"    ref: " + shaB}; !reflect.DeepEqual(changed, want) {
				t.Errorf("changed lines: got %q, want %q", changed, want)
			}
			if res.profileAdded || res.state != "updated" {
				t.Errorf("profileAdded=%v state=%q", res.profileAdded, res.state)
			}
		})
	}
}

// availability values other than beta are not touched when a release goes GA.
func TestPromotionKeepsOtherAvailability(t *testing.T) {
	docs := docsHead + `  - display-name: "v27.2.0-rc.1"
    ref: ` + shaA + `
    slug: v27.2.0
    availability: stable
    profile: v27_2_0
` + devEntry
	r, _ := parseTag("v27.2.0")
	res, err := pin(docs, varsSource, r, shaB)
	if err != nil {
		t.Fatal(err)
	}
	got := parseDocs(t, res.docs).blocks["v27.2.0"]
	if want := entry("v27.2.0", shaB, "v27.2.0", "stable", "v27_2_0"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A pre-release over an entry without a profile line still gets availability.
func TestPreReleaseWithoutProfileLine(t *testing.T) {
	docs := docsHead + `  - display-name: "v27.2.0-rc.1"
    ref: ` + shaA + `
    slug: v27.2.0
` + devEntry
	r, _ := parseTag("v27.2.0-rc.2")
	res, err := pin(docs, varsSource, r, shaB)
	if err != nil {
		t.Fatal(err)
	}
	got := parseDocs(t, res.docs).blocks["v27.2.0"]
	want := "  - display-name: \"v27.2.0-rc.2\"\n    ref: " + shaB + "\n    slug: v27.2.0\n    availability: beta"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPinErrors(t *testing.T) {
	noRef := docsHead + `  - display-name: "v27.1.0"
    slug: v27.1.0
    profile: v27_1_0
` + devEntry
	tests := []struct {
		name    string
		docs    string
		vars    string
		tag     string
		wantErr string
	}{
		{"entry without a ref", noRef, varsSource, "v27.1.0", "no ref"},
		{"no versions section", "profiles:\n  default:\n    vars: x.yml\n", varsSource, "v27.1.0", "no top-level 'versions:'"},
		{"no profiles section", "versions:\n  - display-name: \"dev\"\n    slug: latest\n", varsSource, "v27.1.0", "no top-level 'profiles:'"},
		{"versions before profiles", "versions:\n  - display-name: \"dev\"\n    slug: latest\nprofiles:\n  default:\n    vars: x.yml\n", varsSource, "v27.1.0", "before 'versions:'"},
		{"no version entries", "profiles:\n  default:\n    vars: x.yml\n\nversions:\n", varsSource, "v27.1.0", "no version entries"},
		{"vars without the vars key", layouts[0].docs, "network_operator_version: x\n", "v27.1.0", "no top-level 'vars:'"},
		{"vars without variables", layouts[0].docs, "vars:\n", "v27.1.0", "no variables"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := parseTag(tt.tag)
			_, err := pin(tt.docs, tt.vars, r, shaA)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestParseTag(t *testing.T) {
	tests := []struct {
		tag     string
		ok      bool
		base    string
		profile string
		beta    bool
	}{
		{"v26.10.0", true, "v26.10.0", "v26_10_0", false},
		{"v26.10.0-rc.1", true, "v26.10.0", "v26_10_0", true},
		{"v26.10.0-beta", true, "v26.10.0", "v26_10_0", true},
		{"v26.10.0-rc.1-hotfix", true, "v26.10.0", "v26_10_0", true},
		{"v1.2.3", true, "v1.2.3", "v1_2_3", false},
		{"26.10.0", false, "", "", false},
		{"v26.10", false, "", "", false},
		{"v26.10.0-", false, "", "", false},
		{"v26.10.0-.x", false, "", "", false},
		{"v26.10.0-rc/1", false, "", "", false},
		{"v26.10.0-rc 1", false, "", "", false},
		{"v26.10.0+build", false, "", "", false},
		{"", false, "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			r, ok := parseTag(tt.tag)
			if ok != tt.ok {
				t.Fatalf("parseTag(%q) ok = %v, want %v", tt.tag, ok, tt.ok)
			}
			if !ok {
				return
			}
			if r.base != tt.base || r.profile != tt.profile || r.beta != tt.beta || r.tag != tt.tag {
				t.Errorf("parseTag(%q) = %+v", tt.tag, r)
			}
		})
	}
}

func TestVersionOrder(t *testing.T) {
	tests := []struct {
		a, b string
		less bool
	}{
		{"v26.9.0", "v26.10.0", true},
		{"v26.10.0", "v26.9.0", false},
		{"v25.10.0", "v26.10.0", true},
		{"24.4.0", "v26.10.0", true},
		{"v26.10.0", "v26.10.1", true},
		{"v26.10.0", "v26.10.0", false},
	}
	for _, tt := range tests {
		a, okA := parseVersion(tt.a)
		b, okB := parseVersion(tt.b)
		if !okA || !okB {
			t.Fatalf("cannot parse %q or %q", tt.a, tt.b)
		}
		if got := a.less(b); got != tt.less {
			t.Errorf("%s < %s = %v, want %v", tt.a, tt.b, got, tt.less)
		}
	}
	if _, ok := parseVersion("latest"); ok {
		t.Errorf("latest must not parse as a version")
	}
}
