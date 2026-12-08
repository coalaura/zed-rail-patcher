package install

import "railpatch/internal/payload"

type buildHashes struct {
	original string
	patched  string
}

// The manifests in the six published v1.31.0-rail.2 installers, checked
// against the GitHub release asset SHA-256 digests. Both editor hashes must
// match a pair from the same upstream build before we offer recovery.
var rail2 = map[string]buildHashes{
	"darwin/amd64":  {"7346dee858945dc22034c83311fb343c962391fa14b69036ef2ef6617145d2d3", "3979abb7a7da0fc2f677ac7ec4d4338e7d42eacbb9f3872de11edfd6927df3bf"},
	"darwin/arm64":  {"09fe495d7c950e55f9344032075b21c20c30dd76301ccb87f460808fbae0dfc3", "dd7b1a633c6a001a94c45cbc5860ab7c7d2abf3b29da65f3432ef3023ada0fec"},
	"linux/amd64":   {"088c0fa174f11759d7e5180e406be3adef945734e67bf546eca5184fe0c8eb6a", "3572ea59f64d176e075f1426bcd849ede2f5a8a9bc9482f790a891f8e7632ccb"},
	"linux/arm64":   {"e69b6dc2667aa0b41a51e1dd897b813156e09991e2f8d59e57e75b8580678230", "a4f8500d98ceef1a43124336721a9fc498424798ef3a06d3ec24e6b6170b4a4c"},
	"windows/amd64": {"736d0554fb8cd465f61284c2470d8cb87824c597d620357f88e650985a21f8f0", "ce60a2c377fe6f317901f978f54f87cefbd71412cd0ad4f9eff6c810475e8113"},
	"windows/arm64": {"00d7a0a34146388269473e1f1b08ad5bc29f561cb5e6003102feb38937f4aad5", "cfe600cd24e93ba18b0668c33abeda7d480a3c4a9550b165277b960956442df3"},
}

func recognizedPatch(m payload.Manifest, found string) bool {
	if found == m.Patched {
		return true
	}

	old, ok := rail2[m.OS+"/"+m.Arch]
	return ok && m.Version == "1.31.0" && old.original == m.Original && old.patched == found
}
