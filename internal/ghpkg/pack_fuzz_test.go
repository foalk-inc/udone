package ghpkg

import (
	"bytes"
	"crypto/sha1"
	"strings"
	"testing"
	"unicode"
)

func FuzzParsePack(f *testing.F) {
	plainPack, _, _ := buildRepoPack(f, map[string]string{
		"package.json": `{"name":"github.com/acme/greet","version":"1.0.0"}`,
		"src/index.ts": "export const hi = 1;\n",
	}, false)
	annotatedPack, _, _ := buildRepoPack(f, map[string]string{
		"package.json": `{"name":"github.com/acme/greet","version":"1.1.0"}`,
	}, true)

	base := []byte(`{"name":"x","v":1}`)
	target := []byte(`{"name":"x","v":2}`)
	delta := []byte{byte(len(base)), byte(len(target)), 0x80 | 0x10, 16, 2, '2', '}'}
	blobSHA := hashObject(objBlob, target)
	treeData := buildTreeData(f, []treeNode{{mode: "100644", name: "package.json", sha: blobSHA}})
	treeSHA := hashObject(objTree, treeData)
	commitData := []byte("tree " + treeSHA + "\nauthor A <a@example.com> 0 +0000\ncommitter A <a@example.com> 0 +0000\n\ndelta\n")
	ofsPack := buildPackFromEntries(f, []packInput{
		{typ: objBlob, data: base},
		{typ: objOfsDelta, data: delta, baseOff: 0},
		{typ: objTree, data: treeData},
		{typ: objCommit, data: commitData},
	})
	refPack := buildPackFromEntries(f, []packInput{
		{typ: objRefDelta, data: delta, baseSHA: hashObject(objBlob, base)},
		{typ: objBlob, data: base},
		{typ: objTree, data: treeData},
		{typ: objCommit, data: commitData},
	})

	f.Add(plainPack)
	f.Add(annotatedPack)
	f.Add(ofsPack)
	f.Add(refPack)
	f.Add([]byte("PACK\x00\x00\x00\x02\x00\x00\x00\x00"))
	f.Add([]byte("not a pack"))

	lim := packLimits{file: 1 << 20, unpacked: 4 << 20, files: 1000}
	check := func(p []byte) {
		objs, err := parsePack(p, lim)
		if err != nil {
			return
		}
		for sha, obj := range objs {
			if obj.typ == objCommit {
				_, _, _ = extractCommitFiles(objs, sha, sha, "", lim)
				break
			}
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		check(data)
		if len(data) >= 12 {
			sum := sha1.Sum(data)
			withSum := make([]byte, len(data)+len(sum))
			copy(withSum, data)
			copy(withSum[len(data):], sum[:])
			check(withSum)
		}
	})
}

func FuzzParseRefs(f *testing.F) {
	var valid bytes.Buffer
	writePktLine(&valid, "# service=git-upload-pack\n")
	valid.WriteString("0000")
	sha1 := strings.Repeat("a", 40)
	sha2 := strings.Repeat("b", 40)
	sha3 := strings.Repeat("c", 40)
	writePktLine(&valid, sha1+" refs/tags/v1.0.0\x00side-band-64k ofs-delta\n")
	writePktLine(&valid, sha2+" refs/tags/v1.1.0\n")
	writePktLine(&valid, sha3+" refs/tags/v1.1.0^{}\n")
	valid.WriteString("0000")

	f.Add(valid.Bytes())
	f.Add([]byte("0000"))
	f.Add([]byte("0003"))
	f.Add([]byte("zzzzbad"))

	f.Fuzz(func(t *testing.T, data []byte) {
		tags, err := parseRefs(data)
		if err != nil {
			return
		}
		checkTagRefs(t, tags)
	})
}

func FuzzParseGitTags(f *testing.F) {
	sha := func(c string) string { return strings.Repeat(c, 40) }
	f.Add([]byte(sha("a") + "\trefs/tags/v1.0.0\n" + sha("b") + "\trefs/tags/v1.1.0\n" + sha("c") + "\trefs/tags/v1.1.0^{}\n"))
	f.Add([]byte(sha("c") + "\trefs/tags/v2.0.0^{}\r\n"))
	f.Add([]byte(sha("A") + "\trefs/tags/v1.0.0\n"))
	f.Add([]byte("\t\n\t\t"))

	f.Fuzz(func(t *testing.T, data []byte) {
		checkTagRefs(t, parseGitTags(data))
	})
}

// checkTagRefs fails t unless every tag names objects that can be fetched.
func checkTagRefs(t *testing.T, tags map[string]TagRef) {
	t.Helper()
	for name, tr := range tags {
		if !isObjectSHA(tr.RefSHA) || !isObjectSHA(tr.CommitSHA) {
			t.Fatalf("tag %q: %+v is not two object names", name, tr)
		}
	}
}

func FuzzParseNetrc(f *testing.F) {
	f.Add("machine a.test login u password p\n")
	f.Add("machine a.test\r\n  login u\r\n  password p\r\n")
	f.Add("macdef init\nmachine evil.test login x password y\n\nmachine a.test login u password p\n")
	f.Add("machine a.test login u password p\ndefault login d password dp\n")
	f.Add("machine\nlogin")

	f.Fuzz(func(t *testing.T, data string) {
		for _, e := range parseNetrc(data) {
			for _, v := range []string{e.machine, e.login, e.password} {
				if v == "" || strings.ContainsFunc(v, unicode.IsSpace) {
					t.Fatalf("entry %+v has an empty or spaced value", e)
				}
			}
		}
	})
}

func FuzzDemuxSideband(f *testing.F) {
	var sideband bytes.Buffer
	writePktLine(&sideband, "NAK\n")
	writePktLine(&sideband, "\x02progress\n")
	writePktLine(&sideband, "\x01PACK\x00\x00\x00\x02\x00\x00\x00\x00")
	sideband.WriteString("0000")

	var errPkt bytes.Buffer
	writePktLine(&errPkt, "\x03boom\n")

	f.Add(sideband.Bytes())
	f.Add(errPkt.Bytes())
	f.Add([]byte("PACK\x00\x00\x00\x02\x00\x00\x00\x00"))
	f.Add([]byte("0008ERR x\n"))
	f.Add([]byte("0001"))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = demuxSideband(data)
	})
}
