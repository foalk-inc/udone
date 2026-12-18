package ghpkg

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/mod/sumdb/dirhash"
)

const (
	// maxPack bounds the downloaded packfile size.
	maxPack       = 256 << 20
	maxDeltaDepth = 64
)

type packLimits struct {
	file, unpacked int64
	files          int
}

var defaultLimits = packLimits{file: 128 << 20, unpacked: 512 << 20, files: 50_000}

// Unpack reads pack, a git packfile v2, verifies wantSHA and expectedCommitSHA,
// writes the regular files of the commit's tree (or subdir when non-empty) into
// dir, and returns their dirhash h1 sum.
func Unpack(pack []byte, wantSHA, expectedCommitSHA, subdir, dir string) (string, error) {
	files, sum, err := readPackFiles(pack, wantSHA, expectedCommitSHA, subdir, defaultLimits)
	if err != nil {
		return "", err
	}
	for name, content := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(file, content, 0o644); err != nil {
			return "", err
		}
	}
	return sum, nil
}

// Hash verifies pack at wantSHA / expectedCommitSHA and returns the dirhash h1
// sum of its files (within subdir when non-empty), its package.json, and when
// the tag was made, as released gives it.
func Hash(pack []byte, wantSHA, expectedCommitSHA, subdir string) (sum string, manifest []byte, made time.Time, err error) {
	objs, err := parsePack(pack, defaultLimits)
	if err != nil {
		return "", nil, time.Time{}, err
	}
	files, sum, err := extractCommitFiles(objs, wantSHA, expectedCommitSHA, subdir, defaultLimits)
	if err != nil {
		return "", nil, time.Time{}, err
	}
	manifest, ok := files["package.json"]
	if !ok {
		if subdir != "" {
			return "", nil, time.Time{}, fmt.Errorf("packfile: no package.json in %s", subdir)
		}
		return "", nil, time.Time{}, errors.New("packfile: no package.json at the top of the repository")
	}
	if made, err = released(objs, wantSHA); err != nil {
		return "", nil, time.Time{}, err
	}
	return sum, manifest, made, nil
}

// released is when the tag naming wantSHA was made, as git records it: the
// tagger's date of an annotated tag, or the committer's of the commit a
// lightweight tag names. Whoever made the tag set that date.
func released(objs map[string]gitObject, wantSHA string) (time.Time, error) {
	obj, ok := objs[wantSHA]
	if !ok {
		return time.Time{}, fmt.Errorf("packfile: wanted object %s missing", wantSHA)
	}
	field := "committer "
	if obj.typ == objTag {
		field = "tagger "
	}
	for line := range strings.SplitSeq(string(obj.data), "\n") {
		if line == "" {
			break // the headers end; the message follows
		}
		v, ok := strings.CutPrefix(line, field)
		if !ok {
			continue
		}
		// "Name <email> 1700000000 +0900"
		fields := strings.Fields(v[strings.LastIndexByte(v, '>')+1:])
		if len(fields) != 2 {
			break
		}
		unix, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			break
		}
		return time.Unix(unix, 0), nil
	}
	return time.Time{}, fmt.Errorf("packfile: %s %s has no %sdate", obj.typ, wantSHA, field)
}

type objType uint8

const (
	objCommit   objType = 1
	objTree     objType = 2
	objBlob     objType = 3
	objTag      objType = 4
	objOfsDelta objType = 6
	objRefDelta objType = 7
)

func (t objType) String() string {
	switch t {
	case objCommit:
		return "commit"
	case objTree:
		return "tree"
	case objBlob:
		return "blob"
	case objTag:
		return "tag"
	default:
		return "unknown"
	}
}

type gitObject struct {
	typ  objType
	data []byte
}

type rawPackEntry struct {
	offset  int64
	typ     objType
	data    []byte
	baseOff int64
	baseSHA string
}

func readPackFiles(pack []byte, wantSHA, expectedCommitSHA, subdir string, lim packLimits) (map[string][]byte, string, error) {
	objs, err := parsePack(pack, lim)
	if err != nil {
		return nil, "", err
	}
	return extractCommitFiles(objs, wantSHA, expectedCommitSHA, subdir, lim)
}

func parsePack(pack []byte, lim packLimits) (map[string]gitObject, error) {
	if len(pack) < 32 {
		return nil, errors.New("packfile: too short")
	}
	if string(pack[:4]) != "PACK" {
		return nil, fmt.Errorf("packfile: bad magic %q", pack[:4])
	}
	ver := binary.BigEndian.Uint32(pack[4:8])
	if ver != 2 {
		return nil, fmt.Errorf("packfile: unsupported version %d", ver)
	}
	countU := binary.BigEndian.Uint32(pack[8:12])
	if countU == 0 || uint64(countU) > uint64(lim.files)*4 || uint64(countU) > uint64(len(pack)-32) {
		return nil, fmt.Errorf("packfile: invalid object count %d", countU)
	}
	count := int(countU)
	sum := sha1.Sum(pack[:len(pack)-20])
	if !bytes.Equal(sum[:], pack[len(pack)-20:]) {
		return nil, errors.New("packfile: trailing SHA-1 mismatch")
	}

	r := bytes.NewReader(pack[:len(pack)-20])
	if _, err := r.Seek(12, io.SeekStart); err != nil {
		return nil, err
	}

	entries := make([]rawPackEntry, count)
	byOffset := make(map[int64]int, count)
	var totalUnpacked int64
	for i := range count {
		off, err := r.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, err
		}
		byOffset[off] = i

		b, err := r.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("packfile: object %d header: %w", i, err)
		}
		typ := objType((b >> 4) & 7)
		for b&0x80 != 0 {
			b, err = r.ReadByte()
			if err != nil {
				return nil, fmt.Errorf("packfile: object %d size: %w", i, err)
			}
		}

		entry := rawPackEntry{offset: off, typ: typ}
		switch typ {
		case objOfsDelta:
			b, err = r.ReadByte()
			if err != nil {
				return nil, fmt.Errorf("packfile: object %d ofs-delta: %w", i, err)
			}
			rel := int64(b & 0x7f)
			for b&0x80 != 0 {
				b, err = r.ReadByte()
				if err != nil {
					return nil, fmt.Errorf("packfile: object %d ofs-delta: %w", i, err)
				}
				if rel > (math.MaxInt64>>7)-1 {
					return nil, fmt.Errorf("packfile: object %d ofs-delta overflow", i)
				}
				rel = ((rel + 1) << 7) | int64(b&0x7f)
			}
			if rel <= 0 || rel >= off {
				return nil, fmt.Errorf("packfile: object %d invalid ofs-delta offset %d", i, rel)
			}
			entry.baseOff = off - rel
		case objRefDelta:
			var sha [20]byte
			if _, err := io.ReadFull(r, sha[:]); err != nil {
				return nil, fmt.Errorf("packfile: object %d ref-delta: %w", i, err)
			}
			entry.baseSHA = hex.EncodeToString(sha[:])
		}

		data, err := readZlibObject(r, lim.file)
		if err != nil {
			return nil, fmt.Errorf("packfile: object %d: %w", i, err)
		}
		totalUnpacked += int64(len(data))
		if totalUnpacked > lim.unpacked {
			return nil, fmt.Errorf("packfile: unpacked objects exceed %d bytes", lim.unpacked)
		}
		entry.data = data
		entries[i] = entry
	}

	return resolvePackEntries(entries, byOffset, lim)
}

func readZlibObject(r io.Reader, maxBytes int64) (data []byte, err error) {
	zr, err := zlib.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("zlib: %w", err)
	}
	defer func() { err = errors.Join(err, zr.Close()) }()
	data, err = io.ReadAll(io.LimitReader(zr, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("object exceeds %d bytes", maxBytes)
	}
	return data, nil
}

func resolvePackEntries(entries []rawPackEntry, byOffset map[int64]int, lim packLimits) (map[string]gitObject, error) {
	count := len(entries)
	objs := make(map[string]gitObject, count)
	resolved := make([]gitObject, count)
	done := make([]bool, count)
	visiting := make([]bool, count)
	var resolvedBytes int64

	applyResolved := func(base gitObject, delta []byte) (gitObject, error) {
		out, err := applyDelta(base.data, delta, lim.file)
		if err != nil {
			return gitObject{}, err
		}
		resolvedBytes += int64(len(out))
		if resolvedBytes > lim.unpacked {
			return gitObject{}, fmt.Errorf("packfile: resolved deltas exceed %d bytes", lim.unpacked)
		}
		return gitObject{typ: base.typ, data: out}, nil
	}

	var resolve func(i, depth int) (gitObject, error)
	resolve = func(i, depth int) (gitObject, error) {
		if done[i] {
			return resolved[i], nil
		}
		if visiting[i] {
			return gitObject{}, errors.New("packfile: delta cycle")
		}
		if depth > maxDeltaDepth {
			return gitObject{}, fmt.Errorf("packfile: delta depth exceeds %d", maxDeltaDepth)
		}
		visiting[i] = true
		defer func() { visiting[i] = false }()

		e := entries[i]
		var obj gitObject
		switch e.typ {
		case objCommit, objTree, objBlob, objTag:
			obj = gitObject{typ: e.typ, data: e.data}
		case objOfsDelta:
			baseIdx, ok := byOffset[e.baseOff]
			if !ok {
				return gitObject{}, fmt.Errorf("packfile: missing OFS_DELTA base at %d", e.baseOff)
			}
			base, err := resolve(baseIdx, depth+1)
			if err != nil {
				return gitObject{}, err
			}
			obj, err = applyResolved(base, e.data)
			if err != nil {
				return gitObject{}, err
			}
		case objRefDelta:
			base, ok := objs[e.baseSHA]
			if !ok {
				return gitObject{}, fmt.Errorf("packfile: missing REF_DELTA base %s", e.baseSHA)
			}
			var err error
			obj, err = applyResolved(base, e.data)
			if err != nil {
				return gitObject{}, err
			}
		default:
			return gitObject{}, fmt.Errorf("packfile: unknown object type %d", e.typ)
		}
		sha := hashObject(obj.typ, obj.data)
		objs[sha] = obj
		resolved[i] = obj
		done[i] = true
		return obj, nil
	}

	// Resolve non-delta and OFS_DELTA first, then iteratively resolve REF_DELTA
	// chains until all objects are resolved or no progress is made.
	for i := range count {
		if entries[i].typ != objRefDelta {
			if _, err := resolve(i, 0); err != nil {
				return nil, err
			}
		}
	}
	for pass := 0; ; pass++ {
		progressed := false
		remaining := false
		var lastErr error
		for i := range count {
			if done[i] {
				continue
			}
			remaining = true
			if _, ok := objs[entries[i].baseSHA]; ok {
				if _, err := resolve(i, 0); err != nil {
					return nil, err
				}
				progressed = true
			} else {
				lastErr = fmt.Errorf("packfile: missing REF_DELTA base %s", entries[i].baseSHA)
			}
		}
		if !remaining {
			break
		}
		if !progressed {
			return nil, lastErr
		}
		if pass+1 >= maxDeltaDepth {
			return nil, fmt.Errorf("packfile: delta depth exceeds %d", maxDeltaDepth)
		}
	}
	return objs, nil
}

func hashObject(t objType, data []byte) string {
	h := sha1.New()
	h.Write([]byte(t.String() + " " + strconv.Itoa(len(data)) + "\x00"))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func applyDelta(base, delta []byte, maxBytes int64) ([]byte, error) {
	pos := 0
	readVarint := func() (int, error) {
		val := 0
		shift := 0
		for {
			if pos >= len(delta) {
				return 0, errors.New("packfile: truncated delta varint")
			}
			b := delta[pos]
			pos++
			val |= int(b&0x7f) << shift
			if b&0x80 == 0 {
				return val, nil
			}
			shift += 7
			if shift >= 63 {
				return 0, errors.New("packfile: delta varint overflow")
			}
		}
	}
	baseSize, err := readVarint()
	if err != nil {
		return nil, err
	}
	if baseSize != len(base) {
		return nil, fmt.Errorf("packfile: delta base size mismatch: got %d want %d", len(base), baseSize)
	}
	targetSize, err := readVarint()
	if err != nil {
		return nil, err
	}
	if targetSize < 0 || int64(targetSize) > maxBytes {
		return nil, fmt.Errorf("packfile: delta target size %d exceeds %d bytes", targetSize, maxBytes)
	}
	out := make([]byte, 0, targetSize)
	for pos < len(delta) {
		cmd := delta[pos]
		pos++
		if cmd&0x80 != 0 {
			var off, sz uint64
			for i := range 4 {
				if cmd&(1<<i) != 0 {
					if pos >= len(delta) {
						return nil, errors.New("packfile: truncated delta copy offset")
					}
					off |= uint64(delta[pos]) << (8 * i)
					pos++
				}
			}
			for i := range 3 {
				if cmd&(0x10<<i) != 0 {
					if pos >= len(delta) {
						return nil, errors.New("packfile: truncated delta copy size")
					}
					sz |= uint64(delta[pos]) << (8 * i)
					pos++
				}
			}
			if sz == 0 {
				sz = 0x10000
			}
			if off+sz > uint64(len(base)) {
				return nil, fmt.Errorf("packfile: delta copy [%d:%d] out of range (%d)", off, off+sz, len(base))
			}
			if uint64(len(out))+sz > uint64(targetSize) {
				return nil, fmt.Errorf("packfile: delta output exceeds target size %d", targetSize)
			}
			out = append(out, base[off:off+sz]...)
		} else if cmd != 0 {
			n := int(cmd)
			if pos+n > len(delta) {
				return nil, errors.New("packfile: truncated delta insert")
			}
			if len(out)+n > targetSize {
				return nil, fmt.Errorf("packfile: delta output exceeds target size %d", targetSize)
			}
			out = append(out, delta[pos:pos+n]...)
			pos += n
		} else {
			return nil, errors.New("packfile: unexpected delta opcode 0")
		}
	}
	if len(out) != targetSize {
		return nil, fmt.Errorf("packfile: delta target size mismatch: got %d want %d", len(out), targetSize)
	}
	return out, nil
}

func extractCommitFiles(objs map[string]gitObject, wantSHA, expectedCommitSHA, subdir string, lim packLimits) (map[string][]byte, string, error) {
	obj, ok := objs[wantSHA]
	if !ok {
		return nil, "", fmt.Errorf("packfile: wanted object %s missing", wantSHA)
	}
	commitSHA := wantSHA
	if obj.typ == objTag {
		target := ""
		for line := range strings.SplitSeq(string(obj.data), "\n") {
			if v, ok := strings.CutPrefix(line, "object "); ok {
				target = strings.TrimSpace(v)
				break
			}
		}
		if target != expectedCommitSHA {
			return nil, "", fmt.Errorf("packfile: tag points to %s, want %s", target, expectedCommitSHA)
		}
		commitSHA = target
		obj, ok = objs[commitSHA]
		if !ok {
			return nil, "", fmt.Errorf("packfile: commit %s missing", commitSHA)
		}
	} else if commitSHA != expectedCommitSHA {
		return nil, "", fmt.Errorf("packfile: fetched commit %s, want %s", commitSHA, expectedCommitSHA)
	}
	if obj.typ != objCommit {
		return nil, "", fmt.Errorf("packfile: object %s is %s, not commit", commitSHA, obj.typ)
	}

	treeSHA := ""
	for line := range strings.SplitSeq(string(obj.data), "\n") {
		if v, ok := strings.CutPrefix(line, "tree "); ok {
			treeSHA = strings.TrimSpace(v)
			break
		}
	}
	if treeSHA == "" {
		return nil, "", errors.New("packfile: commit has no tree")
	}
	if subdir != "" {
		if !safeName(subdir) {
			return nil, "", fmt.Errorf("packfile: unsafe subdir %q", subdir)
		}
		var err error
		treeSHA, err = findSubtree(objs, treeSHA, subdir)
		if err != nil {
			return nil, "", err
		}
	}

	files := map[string][]byte{}
	var names []string
	var unpacked int64
	visitedTrees := map[string]bool{}

	var walk func(tSHA, prefix string) error
	walk = func(tSHA, prefix string) error {
		if visitedTrees[tSHA] {
			return fmt.Errorf("packfile: tree cycle at %s", tSHA)
		}
		visitedTrees[tSHA] = true
		defer delete(visitedTrees, tSHA)

		tObj, ok := objs[tSHA]
		if !ok || tObj.typ != objTree {
			return fmt.Errorf("packfile: missing tree %s", tSHA)
		}
		data := tObj.data
		for len(data) > 0 {
			mode, name, entrySHA, rest, err := nextTreeEntry(data)
			if err != nil {
				return err
			}
			data = rest

			full := name
			if prefix != "" {
				full = prefix + "/" + name
			}
			if !safeName(full) {
				return fmt.Errorf("packfile: unsafe path %q", full)
			}
			switch mode {
			case "40000", "040000":
				if err := walk(entrySHA, full); err != nil {
					return err
				}
			case "100644", "100755":
				if _, dup := files[full]; dup {
					return fmt.Errorf("packfile: %s twice", full)
				}
				if len(names) >= lim.files {
					return fmt.Errorf("packfile: more than %d files", lim.files)
				}
				bObj, ok := objs[entrySHA]
				if !ok || bObj.typ != objBlob {
					return fmt.Errorf("packfile: missing blob %s for %s", entrySHA, full)
				}
				if int64(len(bObj.data)) > lim.file {
					return fmt.Errorf("packfile: %s exceeds %d bytes", full, lim.file)
				}
				unpacked += int64(len(bObj.data))
				if unpacked > lim.unpacked {
					return fmt.Errorf("packfile: files of more than %d bytes in all", lim.unpacked)
				}
				files[full] = bObj.data
				names = append(names, full)
			case "120000", "160000":
				// Symlinks and submodules are not regular files; skip them.
			default:
				return fmt.Errorf("packfile: unexpected tree mode %s for %s", mode, full)
			}
		}
		return nil
	}
	if err := walk(treeSHA, ""); err != nil {
		return nil, "", err
	}
	if len(names) == 0 {
		return nil, "", errors.New("packfile: no files")
	}
	slices.Sort(names)
	sum, err := dirhash.Hash1(names, func(name string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(files[name])), nil
	})
	return files, sum, err
}

// findSubtree walks each segment of subdir inside treeSHA and returns the
// target tree's SHA.
func findSubtree(objs map[string]gitObject, treeSHA, subdir string) (string, error) {
	cur := treeSHA
	for seg := range strings.SplitSeq(subdir, "/") {
		tObj, ok := objs[cur]
		if !ok || tObj.typ != objTree {
			return "", fmt.Errorf("packfile: missing tree %s", cur)
		}
		data := tObj.data
		next := ""
		for len(data) > 0 {
			mode, name, entrySHA, rest, err := nextTreeEntry(data)
			if err != nil {
				return "", err
			}
			data = rest
			if (mode == "40000" || mode == "040000") && name == seg {
				next = entrySHA
				break
			}
		}
		if next == "" {
			return "", fmt.Errorf("packfile: subdirectory %q not found", subdir)
		}
		cur = next
	}
	return cur, nil
}

// nextTreeEntry parses the first entry of a git tree object and returns its
// mode, name, object SHA and the rest of the tree.
func nextTreeEntry(data []byte) (mode, name, sha string, rest []byte, err error) {
	sp := bytes.IndexByte(data, ' ')
	if sp < 0 {
		return "", "", "", nil, errors.New("packfile: malformed tree entry mode")
	}
	mode = string(data[:sp])
	data = data[sp+1:]
	nul := bytes.IndexByte(data, 0)
	if nul < 0 || len(data) < nul+1+20 {
		return "", "", "", nil, errors.New("packfile: malformed tree entry name")
	}
	name = string(data[:nul])
	sha = hex.EncodeToString(data[nul+1 : nul+21])
	return mode, name, sha, data[nul+21:], nil
}

// safeName reports whether name, a path inside a repository tree, stays inside
// the directory it is unpacked into on every system: relative, with no "..",
// no empty or "." element, no backslash and no colon.
func safeName(name string) bool {
	return name != "" && !strings.ContainsAny(name, "\\:") && path.Clean(name) == name &&
		filepath.IsLocal(name) && filepath.IsLocal(filepath.FromSlash(name))
}
