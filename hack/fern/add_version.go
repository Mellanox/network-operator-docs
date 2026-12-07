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

// Command addversion pins a released version in fern/docs.yml.
//
// The tag is vX.Y.Z for a GA release, or vX.Y.Z-suffix (for example v26.10.0-rc.1)
// for a pre-release. Everything is keyed by the base version vX.Y.Z, so a
// pre-release and the GA release that follows it share one entry.
//
// It reads the docs/common/vars.yml of the release commit from stdin and:
//   - writes it to fern/vars/<base>.yml (never fern/vars/<base>-<suffix>.yml),
//   - adds a v<major>_<minor>_<patch> profile that points at that file,
//   - adds a version entry pinned to the release commit (ref). The slug is the
//     base version and the display name is the tag.
//   - orders the pinned entries. Fern shows the first entry by default, so the GA
//     versions come first, newest first, and the pre-releases (availability: beta)
//     follow, newest first. The default is therefore the newest GA version, and a
//     pre-release never takes it (unless no GA version is pinned yet). Versions are
//     compared as numbers, so v26.10.0 is newer than v26.9.0, and a GA patch of an
//     older line (v25.4.1) lands next to its line (above v25.4.0), not first. The
//     entries are ordered again on every run, so a pre-release that becomes GA moves
//     up. The unreleased docs entry (no ref) keeps its place.
//   - for a pre-release, sets availability: beta on that entry. A later GA run for
//     the same base version removes it.
//
// Running it again for the same base version refreshes the vars file, the ref and
// the display name. A pre-release never replaces an entry that is already GA, nor
// a newer pre-release (v27.2.0-rc.1 after v27.2.0-rc.2); suffixes are ordered like
// SemVer pre-releases, so rc.2 < rc.10 and beta < rc.
//
// Run the tests with:
//
//	go test hack/fern/add_version.go hack/fern/add_version_test.go
//
// Usage, from the repository root:
//
//	git show <sha>:docs/common/vars.yml | go run hack/fern/add_version.go --tag v26.10.0 --sha <sha>
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	tagPattern     = `^v(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z][0-9A-Za-z.-]*))?$`
	versionPattern = `^v?(\d+)\.(\d+)\.(\d+)$`
	shaPattern     = `^[0-9a-f]{40}$`
)

var (
	tagPatternRE     = regexp.MustCompile(tagPattern)
	versionPatternRE = regexp.MustCompile(versionPattern)
	shaPatternRE     = regexp.MustCompile(shaPattern)
)

// semver is a numeric MAJOR.MINOR.PATCH version.
type semver [3]int

func (a semver) less(b semver) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// parseVersion reads "v26.10.0" or "26.10.0".
func parseVersion(text string) (semver, bool) {
	m := versionPatternRE.FindStringSubmatch(text)
	if m == nil {
		return semver{}, false
	}
	var v semver
	for i := range v {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return semver{}, false
		}
		v[i] = n
	}
	return v, true
}

// release describes a tag such as v26.10.0 (GA) or v26.10.0-rc.1 (pre-release).
type release struct {
	tag     string // as given, for example v26.10.0-rc.1
	base    string // without the suffix, for example v26.10.0
	profile string // profile name, for example v26_10_0
	beta    bool   // true for a pre-release
	suffix  string // the pre-release suffix without the hyphen, for example rc.1
	version semver // numeric base version
}

// comparePrerelease orders two pre-release suffixes by SemVer 2.0 precedence and
// returns -1, 0 or 1. The suffixes are split at dots. Identifiers made of digits
// compare as numbers (rc.2 < rc.10), the others compare as text (beta < rc), and a
// number is lower than text. When all shared identifiers are equal the shorter
// suffix is lower (rc < rc.1).
func comparePrerelease(a, b string) int {
	// Walk both suffixes one identifier at a time, without splitting them into
	// slices. strings.Cut reports whether a dot was found, that is, whether
	// another identifier follows.
	for {
		x, restA, moreA := strings.Cut(a, ".")
		y, restB, moreB := strings.Cut(b, ".")
		if c := compareIdentifier(x, y); c != 0 {
			return c
		}
		switch {
		case !moreA && !moreB:
			return 0
		case !moreA:
			return -1
		case !moreB:
			return 1
		}
		a, b = restA, restB
	}
}

func isNumeric(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

func compareIdentifier(a, b string) int {
	an, bn := isNumeric(a), isNumeric(b)
	switch {
	case an && bn:
		// Compare as numbers without converting, so a long number cannot overflow.
		a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
		if len(a) != len(b) {
			if len(a) < len(b) {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	case an:
		return -1
	case bn:
		return 1
	}
	return strings.Compare(a, b)
}

func parseTag(tag string) (release, bool) {
	m := tagPatternRE.FindStringSubmatch(tag)
	if m == nil {
		return release{}, false
	}
	// The tag pattern has already matched the three numbers, so read them directly
	// instead of matching the version pattern a second time.
	var version semver
	for i := range version {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return release{}, false
		}
		version[i] = n
	}
	return release{
		tag:     tag,
		base:    "v" + m[1] + "." + m[2] + "." + m[3],
		profile: "v" + m[1] + "_" + m[2] + "_" + m[3],
		beta:    m[4] != "",
		suffix:  m[4],
		version: version,
	}, true
}

func die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "addversion: "+format+"\n", args...)
	os.Exit(1)
}

// repoRoot finds the repository root by walking up from the working directory
// until fern/docs.yml exists, so the tool also works from a subdirectory.
func repoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		die("cannot get the working directory: %v", err)
	}
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(dir, "fern", "docs.yml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	die("cannot find fern/docs.yml above the working directory; run this from the repository")
	return ""
}

// splitLines splits text into lines, ignoring the final newline.
func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func varsFile(r release, sha, source string) (string, error) {
	lines := splitLines(source)
	start := -1
	for i, line := range lines {
		if line == "vars:" {
			start = i
			break
		}
	}
	if start < 0 {
		return "", errors.New("the vars file has no top-level 'vars:' key")
	}
	body := lines[start:]
	if len(body) < 2 {
		return "", errors.New("the vars file has no variables")
	}
	header := []string{
		fmt.Sprintf("# Variables for the pinned %s version, read through the `%s` profile in", r.base, r.profile),
		"# fern/docs.yml. Fern reads a profile's file from the working tree, not from the",
		fmt.Sprintf("# pinned commit, so this is a copy of docs/common/vars.yml at that ref (%s, tag %s).", sha[:8], r.tag),
		"# Written by hack/fern/add_version.go.",
	}
	return strings.Join(append(header, body...), "\n") + "\n", nil
}

func topLevelIndex(lines []string, key string) (int, error) {
	for i, line := range lines {
		if strings.TrimRight(line, " \t") == key {
			return i, nil
		}
	}
	return -1, fmt.Errorf("fern/docs.yml has no top-level '%s'", key)
}

func insert(lines []string, at int, block []string) []string {
	out := make([]string, 0, len(lines)+len(block))
	out = append(out, lines[:at]...)
	out = append(out, block...)
	out = append(out, lines[at:]...)
	return out
}

func addProfile(lines []string, r release) ([]string, bool, error) {
	start, err := topLevelIndex(lines, "profiles:")
	if err != nil {
		return nil, false, err
	}
	end, err := topLevelIndex(lines, "versions:")
	if err != nil {
		return nil, false, err
	}
	if end < start {
		return nil, false, errors.New("expected 'profiles:' before 'versions:' in fern/docs.yml")
	}
	for _, line := range lines[start:end] {
		if strings.TrimRight(line, " \t") == "  "+r.profile+":" {
			return lines, false, nil
		}
	}
	insertAt := end
	for insertAt > start && strings.TrimSpace(lines[insertAt-1]) == "" {
		insertAt--
	}
	block := []string{"  " + r.profile + ":", "    vars: ./vars/" + r.base + ".yml"}
	return insert(lines, insertAt, block), true, nil
}

func hasLine(block []string, want string) bool {
	for _, line := range block {
		if strings.TrimSpace(line) == want {
			return true
		}
	}
	return false
}

func hasPrefix(line, prefix string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " \t"), prefix)
}

// displayName reads the value of the "- display-name:" line that opens an entry.
func displayName(line string) string {
	value := strings.TrimPrefix(strings.TrimSpace(line), "- display-name:")
	return strings.Trim(strings.TrimSpace(value), `"'`)
}

// refreshEntry updates an existing entry for the same base version: display name,
// ref and availability.
func refreshEntry(block []string, r release, sha string) ([]string, error) {
	if r.beta {
		current := displayName(block[0])
		// GA names have no hyphen (v26.10.0, 24.4.0); pre-release names do (v26.10.0-rc.1).
		if !strings.Contains(current, "-") {
			return nil, fmt.Errorf("%s is already pinned as GA (%q); not replacing it with pre-release %s",
				r.base, current, r.tag)
		}
		// Pre-releases of one version can be pinned at the same time, and a late run
		// must not put an older one over a newer one. Decide before anything is
		// replaced, and refuse when the order cannot be told.
		pinned, ok := parseTag("v" + strings.TrimPrefix(current, "v"))
		if !ok || !pinned.beta || pinned.base != r.base {
			return nil, fmt.Errorf("the %s entry is named %q, so it cannot be compared with %s; fix its display name first",
				r.base, current, r.tag)
		}
		if comparePrerelease(r.suffix, pinned.suffix) < 0 {
			return nil, fmt.Errorf("%s is older than %s, which is already pinned; not replacing it", r.tag, pinned.tag)
		}
	}
	block[0] = fmt.Sprintf("  - display-name: %q", r.tag)

	refAt, availAt, profileAt := -1, -1, -1
	for i, line := range block {
		switch {
		case hasPrefix(line, "ref:"):
			refAt = i
		case hasPrefix(line, "availability:"):
			availAt = i
		case hasPrefix(line, "profile:"):
			profileAt = i
		}
	}
	if refAt < 0 {
		return nil, fmt.Errorf("the %s entry in fern/docs.yml has no ref to update", r.base)
	}
	indent := block[refAt][:len(block[refAt])-len(strings.TrimLeft(block[refAt], " \t"))]
	block[refAt] = indent + "ref: " + sha

	switch {
	case r.beta && availAt >= 0:
		block[availAt] = indent + "availability: beta"
	case r.beta && profileAt >= 0:
		block = insert(block, profileAt, []string{indent + "availability: beta"})
	case r.beta:
		block = append(block, indent+"availability: beta")
	case availAt >= 0 && strings.TrimSpace(block[availAt]) == "availability: beta":
		// GA after a pre-release: the version is no longer beta.
		block = append(block[:availAt], block[availAt+1:]...)
	}
	return block, nil
}

// entryBlock is one entry of the versions list, with the comment lines around it,
// so that the entry can be moved as a unit.
type entryBlock struct {
	lead []string // comment and blank lines above the entry
	body []string // from the "- display-name:" line to the entry's last property
	tail []string // comment lines after the last entry of the file (empty for the others)
}

func (b entryBlock) lines() []string {
	out := make([]string, 0, len(b.lead)+len(b.body)+len(b.tail))
	out = append(out, b.lead...)
	out = append(out, b.body...)
	return append(out, b.tail...)
}

// entryInfo is what the ordering needs to know about an entry.
type entryInfo struct {
	pinned  bool   // has a ref and a slug that is a version; the unreleased docs entry is not
	beta    bool   // availability: beta, that is, a pre-release
	version semver // numeric version of the slug
}

func (b entryBlock) info() entryInfo {
	hasRef, slug, beta := false, "", false
	for _, line := range b.body {
		text := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(text, "ref:"):
			hasRef = true
		case strings.HasPrefix(text, "slug:"):
			slug = strings.Trim(strings.TrimSpace(strings.TrimPrefix(text, "slug:")), `"'`)
		case text == "availability: beta":
			beta = true
		}
	}
	version, ok := parseVersion(slug)
	return entryInfo{pinned: hasRef && ok, beta: beta, version: version}
}

// sortPinned orders the pinned entries, leaving the other entries where they are.
// Fern shows the first entry by default, so the pinned entries go in two groups:
// the GA versions, newest first, then the pre-releases, newest first. The default
// is therefore the newest GA version, and a pre-release never takes it unless
// there is no GA version at all. The entries keep the positions that pinned
// entries had, so the unreleased docs entry (no ref) never moves.
func sortPinned(blocks []entryBlock) {
	var slots []int
	var pinned []entryBlock
	for n, b := range blocks {
		if b.info().pinned {
			slots = append(slots, n)
			pinned = append(pinned, b)
		}
	}
	sort.SliceStable(pinned, func(i, j int) bool {
		a, b := pinned[i].info(), pinned[j].info()
		if a.beta != b.beta {
			return !a.beta
		}
		return b.version.less(a.version)
	})
	for i, n := range slots {
		blocks[n] = pinned[i]
	}
}

// contentEnd returns the end of an entry without the blank and comment lines that
// trail it, so that a new entry lands right after the entry's last property and
// a comment written above the next entry stays with that entry.
func contentEnd(lines []string, first, end int) int {
	for end > first+1 {
		text := strings.TrimSpace(lines[end-1])
		if text != "" && !strings.HasPrefix(text, "#") {
			break
		}
		end--
	}
	return end
}

func addVersion(lines []string, r release, sha string) ([]string, string, error) {
	start, err := topLevelIndex(lines, "versions:")
	if err != nil {
		return nil, "", err
	}
	var entries []int
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "  - display-name:") {
			entries = append(entries, i)
		}
	}
	if len(entries) == 0 {
		return nil, "", errors.New("fern/docs.yml has no version entries")
	}
	bounds := append(append([]int{}, entries...), len(lines))

	// Split the list into entries. The comment lines between two entries go with
	// the entry below them; the lines above the first entry stay where they are.
	blocks := make([]entryBlock, len(entries))
	for n, first := range entries {
		end := bounds[n+1]
		bodyEnd := contentEnd(lines, first, end)
		blocks[n].body = append([]string{}, lines[first:bodyEnd]...)
		if n+1 < len(entries) {
			blocks[n+1].lead = append([]string{}, lines[bodyEnd:end]...)
		} else {
			blocks[n].tail = append([]string{}, lines[bodyEnd:end]...)
		}
	}

	state := "added"
	found := -1
	for n, b := range blocks {
		if hasLine(b.body, "slug: "+r.base) {
			found = n
			break
		}
	}
	if found >= 0 {
		// Existing entry for this base version: refresh it.
		body, err := refreshEntry(blocks[found].body, r, sha)
		if err != nil {
			return nil, "", err
		}
		blocks[found].body = body
		state = "updated"
	} else {
		body := []string{
			fmt.Sprintf("  - display-name: %q", r.tag),
			"    ref: " + sha,
			"    slug: " + r.base,
		}
		if r.beta {
			body = append(body, "    availability: beta")
		}
		body = append(body, "    profile: "+r.profile)
		// Right after the last pinned entry; sortPinned puts it in its place.
		at := 0
		for n, b := range blocks {
			if b.info().pinned {
				at = n + 1
			}
		}
		blocks = append(blocks, entryBlock{})
		copy(blocks[at+1:], blocks[at:])
		blocks[at] = entryBlock{body: body}
	}

	// A new entry, or a pre-release that became GA, may belong somewhere else.
	sortPinned(blocks)

	out := append([]string{}, lines[:entries[0]]...)
	for _, b := range blocks {
		out = append(out, b.lines()...)
	}
	return out, state, nil
}

// result is the outcome of pinning one release.
type result struct {
	docs         string // new fern/docs.yml
	vars         string // content of fern/vars/<base>.yml
	profileAdded bool
	state        string // "added" or "updated"
}

// pin applies a release to the text of fern/docs.yml. It does no I/O, and on an
// error nothing has to be written.
func pin(docs, varsSource string, r release, sha string) (result, error) {
	vars, err := varsFile(r, sha, varsSource)
	if err != nil {
		return result{}, err
	}
	lines := splitLines(docs)
	lines, profileAdded, err := addProfile(lines, r)
	if err != nil {
		return result{}, err
	}
	lines, state, err := addVersion(lines, r, sha)
	if err != nil {
		return result{}, err
	}
	return result{
		docs:         strings.Join(lines, "\n") + "\n",
		vars:         vars,
		profileAdded: profileAdded,
		state:        state,
	}, nil
}

func main() {
	tag := flag.String("tag", "", "release tag: vX.Y.Z (GA) or vX.Y.Z-suffix (pre-release), for example v26.10.0-rc.1")
	sha := flag.String("sha", "", "full SHA of the release commit")
	flag.Parse()

	r, ok := parseTag(*tag)
	if !ok {
		die("tag %q is not of the form vMAJOR.MINOR.PATCH or vMAJOR.MINOR.PATCH-SUFFIX", *tag)
	}
	if !shaPatternRE.MatchString(*sha) {
		die("sha %q is not a full 40-character lowercase SHA", *sha)
	}

	source, err := io.ReadAll(os.Stdin)
	if err != nil {
		die("cannot read stdin: %v", err)
	}

	root := repoRoot()
	docsPath := filepath.Join(root, "fern", "docs.yml")
	res, err := pin(mustRead(docsPath), string(source), r, *sha)
	if err != nil {
		die("%v", err)
	}

	varsPath := filepath.Join(root, "fern", "vars", r.base+".yml")
	mustWrite(varsPath, res.vars)
	mustWrite(docsPath, res.docs)

	fmt.Printf("wrote %s\n", rel(root, varsPath))
	presence := "already present"
	if res.profileAdded {
		presence = "added"
	}
	fmt.Printf("profile %s: %s\n", r.profile, presence)
	kind := "GA"
	if r.beta {
		kind = "pre-release, availability: beta"
	}
	fmt.Printf("version %s (slug %s): %s, %s (ref %s)\n", r.tag, r.base, res.state, kind, *sha)
}

func mustRead(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		die("cannot read %s: %v", path, err)
	}
	return string(content)
}

func mustWrite(path, content string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		die("cannot create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		die("cannot write %s: %v", path, err)
	}
}

func rel(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return relative
}
