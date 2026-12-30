package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"maps"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	inStyle = regexp.MustCompile(`url\(/assets/([^)?]+)\)`)
	inPage  = regexp.MustCompile(`((?:href|src)=")/assets/`)
	script  = regexp.MustCompile(` *<script type="module"`)
	// imported finds what a script names at its top. What it loads later, such as another screen, is not among them.
	imported = regexp.MustCompile(`(?m)^(?:import|export)\b[^;']*'(\.[^']+)'`)
)

// split takes the version out of an address, which is a folder, or v= for what a style or the map names.
func split(r *http.Request) (name, version string) {
	name, ok := strings.CutPrefix(r.URL.Path, prefix)
	if !ok {
		return "", ""
	}
	if folder, rest, _ := strings.Cut(name, "/"); strings.HasPrefix(folder, "v-") {
		return rest, folder[len("v-"):]
	}
	return name, r.URL.Query().Get("v")
}

// versioned returns the files with the version of all of them. In it, styles name the version of each font, and the
// page itself names everything that the first screen needs, so that a browser asks for all of it at once.
func versioned() (files map[string]file, version string) {
	files = load()
	for name, f := range files {
		if path.Ext(name) == ".css" {
			files[name] = made(inStyle.ReplaceAllFunc(f.body, func(all []byte) []byte {
				font := string(inStyle.FindSubmatch(all)[1])
				return []byte("url(" + prefix + font + "?v=" + files[font].tag + ")")
			}), f.kind)
		}
	}
	sum := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		_, _ = io.WriteString(sum, name+files[name].tag) // A hash takes everything.
	}
	version = hex.EncodeToString(sum.Sum(nil)[:8])
	var ahead strings.Builder
	for _, name := range needed(files, "js/app.js", "js/views/station.js") {
		ahead.WriteString(`  <link rel="modulepreload" href="/assets/` + name + "\">\n")
	}
	html := files["index.html"]
	body := script.ReplaceAllStringFunc(string(html.body), func(all string) string { return ahead.String() + all })
	files["index.html"] = made([]byte(inPage.ReplaceAllString(body, "${1}"+prefix+"v-"+version+"/")), html.kind)
	return files, version
}

// needed returns these scripts and all that they import, the nearest first.
func needed(files map[string]file, names ...string) []string {
	for i := 0; i < len(names); i++ {
		for _, one := range imported.FindAllSubmatch(files[names[i]].body, -1) {
			other := path.Join(path.Dir(names[i]), string(one[1]))
			if _, ok := files[other]; ok && !slices.Contains(names, other) {
				names = append(names, other)
			}
		}
	}
	return names
}

// same is what a script is under its address without a version: the one that the page has loaded, and not a
// second copy of it with a state of its own.
func same(name, version string) file {
	return made([]byte("export * from '"+prefix+"v-"+version+"/"+name+"';\n"), types[".js"])
}
