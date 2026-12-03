package lab

import (
	"errors"
	"runtime/debug"
	"strings"
	"testing"
	"testing/fstest"

	"lab/drivers"
)

func TestM3Version(t *testing.T) {
	rev := []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}, {Key: "vcs.modified", Value: "true"}}
	cases := []struct {
		name, ldflags string
		bi            *debug.BuildInfo
		want          string
	}{
		{"ldflags", "v1.4.2", &debug.BuildInfo{Main: debug.Module{Version: "v1.0.0"}}, "v1.4.2"},
		{"module", "", &debug.BuildInfo{Main: debug.Module{Version: "v1.3.0"}}, "v1.3.0"},
		{"devel+git", "", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: rev}, "dev+0123456-dirty"},
		{"clean", "", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: rev[:1]}, "dev+0123456"},
		{"short rev", "", &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}}}, "dev+abc"},
		{"nothing", "", &debug.BuildInfo{}, "dev"},
		{"nil", "", nil, "dev"},
	}
	defer func(v string) { version = v }(version)
	for _, c := range cases {
		version = c.ldflags
		if got := Version(c.bi); got != c.want {
			t.Errorf("%s : Version = %q ; attendu %q", c.name, got, c.want)
		}
	}
}

func TestM3About(t *testing.T) {
	bi := &debug.BuildInfo{
		GoVersion: "go1.27.2",
		Main:      debug.Module{Path: "lab", Version: "v2.1.0"},
		Deps: []*debug.Module{
			{Path: "github.com/zeta/log", Version: "v1.0.0"},
			{Path: "example.com/add", Version: "v1.0.1", Replace: &debug.Module{Path: "./add"}},
			{Path: "github.com/acme/tax", Version: "v1.2.0", Replace: &debug.Module{Path: "github.com/me/tax", Version: "v1.2.1"}},
		},
	}
	want := "relay v2.1.0\ngo 1.27.2\n" +
		"dep example.com/add v1.0.1 => ./add\n" +
		"dep github.com/acme/tax v1.2.0 => github.com/me/tax v1.2.1\n" +
		"dep github.com/zeta/log v1.0.0\n"
	defer func(v string) { version = v }(version)
	version = ""
	if got := About(bi); got != want {
		t.Fatalf("About =\n%s\nattendu\n%s", got, want)
	}
	if bi.Deps[0].Path != "github.com/zeta/log" {
		t.Fatal("About ne doit pas trier bi.Deps sur place")
	}
	if real, ok := debug.ReadBuildInfo(); ok && !strings.HasPrefix(About(real), "relay ") {
		t.Fatal("About(debug.ReadBuildInfo()) doit commencer par \"relay \"")
	}
}

func TestM3New(t *testing.T) {
	app, err := New(fstest.MapFS{"conf.d/a.json": {Data: []byte(`{"queue": "log"}`)}}, drivers.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	if app.Queue.Name() != "log" || app.Config.Workers != 4 {
		t.Fatalf("New = %+v", app)
	}
	_, err = New(fstest.MapFS{"conf.d/a.json": {Data: []byte(`{"queue": "redis"}`)}}, drivers.Builtin())
	if !errors.Is(err, drivers.ErrUnknown) {
		t.Fatalf("queue redis : err = %v ; attendu drivers.ErrUnknown", err)
	}
}
