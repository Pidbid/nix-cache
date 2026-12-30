package narinfo_test

import (
	"reflect"
	"testing"

	"github.com/firefly-engineering/nix-cache/internal/narinfo"
)

const (
	hashA = "fxg723hipr9ji9f038p72j48h41ip344"
	hashB = "c61i4gz5k01hfwfm979s0m23hxb0c733"
)

// app is a narinfo as `nix copy` wrote it, with a signature added.
const app = `StorePath: /nix/store/` + hashA + `-app
URL: nar/13x93j3cn079vg6gmw0mcq5kv1v3j79xc266gxpyknp9qq8w4q51.nar.xz
Compression: xz
FileHash: sha256:13x93j3cn079vg6gmw0mcq5kv1v3j79xc266gxpyknp9qq8w4q51
FileSize: 176
NarHash: sha256:0r4jszywkdpz2bgxd2zzhn8v7crf2rqyz9rk48dvkga2j361pm40
NarSize: 168
References: ` + hashB + `-dep ` + hashA + `-app
Sig: cache.example.org-1:c2lnbmF0dXJl
CA: text:sha256:02p3fbrmgv6zg71g58wx1lks909121vcb2amvbqp8bjhaf3m5xxa
`

func TestParse(t *testing.T) {
	t.Parallel()
	got, err := narinfo.Parse([]byte(app))
	if err != nil {
		t.Fatal(err)
	}
	want := narinfo.Info{
		StorePath:  "/nix/store/" + hashA + "-app",
		URL:        "nar/13x93j3cn079vg6gmw0mcq5kv1v3j79xc266gxpyknp9qq8w4q51.nar.xz",
		References: []string{hashB + "-dep", hashA + "-app"},
		FileSize:   176,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}
}

func TestParseNoReferences(t *testing.T) {
	t.Parallel()
	got, err := narinfo.Parse([]byte("StorePath: /nix/store/" + hashB + "-dep\nURL: nar/x.nar\nReferences: \n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.References) != 0 {
		t.Errorf("References = %q, want none", got.References)
	}
}

func TestParseRejects(t *testing.T) {
	t.Parallel()
	const path, url, refs = "StorePath: /nix/store/" + hashA + "-app\n", "URL: nar/x.nar\n", "References: \n"
	for name, text := range map[string]string{
		"an empty file":            "",
		"a line with no key":       path + url + refs + "garbage\n",
		"no StorePath":             url + refs,
		"no URL":                   path + refs,
		"no References":            path + url,
		"a key given twice":        path + url + refs + refs,
		"a FileSize not a number":  path + url + refs + "FileSize: big\n",
		"a negative FileSize":      path + url + refs + "FileSize: -1\n",
		"a StorePath with no hash": "StorePath: /nix/store/app\n" + url + refs,
		"a reference with no hash": path + url + "References: dep\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got, err := narinfo.Parse([]byte(text)); err == nil {
				t.Errorf("Parse = %+v, want an error", got)
			}
		})
	}
}

func TestHash(t *testing.T) {
	t.Parallel()
	for _, path := range []string{hashA + "-app", "/nix/store/" + hashA + "-app-1.0"} {
		if got, err := narinfo.Hash(path); err != nil || got != hashA {
			t.Errorf("Hash(%q) = %q, %v, want %q", path, got, err, hashA)
		}
	}
	for _, path := range []string{
		"", "app", hashA, hashA + "-", "short-app",
		"/nix/store/" + hashA + "-app/bin/some-tool",
		"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee-app", // e is not in Nix's alphabet
	} {
		if got, err := narinfo.Hash(path); err == nil {
			t.Errorf("Hash(%q) = %q, want an error", path, got)
		}
	}
}
