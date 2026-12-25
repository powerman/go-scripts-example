package main_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/powerman/check"

	main "github.com/powerman/go-scripts-example/scripts/outdated"
)

var (
	errMise = errors.New("stub mise error")
	errGo   = errors.New("stub go error")
)

// world is a stateful fake of tools and modules with newer versions.
type world struct {
	*FakeWorld

	Tools   []main.Update
	Modules []main.Update
}

func newWorld(tools, modules []main.Update) *world {
	w := &world{FakeWorld: NewFakeWorld(), Tools: tools, Modules: modules}
	w.MiseToolsFunc.SetDefaultHook(func() ([]main.Update, error) { return w.Tools, nil })
	w.GoModulesFunc.SetDefaultHook(func() ([]main.Update, error) { return w.Modules, nil })
	return w
}

// table returns lines of a report.
func table(lines ...string) string {
	return strings.Join(lines, "\n") + "\n"
}

func TestApp_Report(tt *testing.T) {
	tt.Parallel()

	tools := []main.Update{
		{Name: "usage", Current: "7.1.5", Latest: "7.2.0"},
		{Name: "go", Current: "1.27.3", Latest: "1.27.4"},
		{Name: "java", Current: "temurin-21", Latest: "temurin-25"},
		{Name: "node", Current: "24.11.0", Latest: "26.1.0"},
	}
	modules := []main.Update{
		{Name: "golang.org/x/mod", Current: "v0.42.0", Latest: "v0.43.0"},
		{Name: "example.com/a", Current: "v1.2.3", Latest: "v1.2.4"},
		{Name: "example.com/b", Current: "v0.0.0-20260101000000-abcdefabcdef", Latest: "v0.0.0-20261101000000-abcdefabcdef"},
	}

	tests := []struct {
		name    string
		opts    main.Options
		tools   []main.Update
		modules []main.Update
		want    string
		wantErr error
	}{
		{
			name:    "All",
			tools:   tools,
			modules: modules,
			want: table(
				"SOURCE  NAME              CURRENT                             LATEST                              LEVEL",
				"go      example.com/a     v1.2.3                              v1.2.4                              patch",
				"go      example.com/b     v0.0.0-20260101000000-abcdefabcdef  v0.0.0-20261101000000-abcdefabcdef  patch",
				"go      golang.org/x/mod  v0.42.0                             v0.43.0                             minor",
				"mise    go                1.27.3                              1.27.4                              patch",
				"mise    java              temurin-21                          temurin-25                          other",
				"mise    node              24.11.0                             26.1.0                              major",
				"mise    usage             7.1.5                               7.2.0                               minor",
			),
		},
		{
			name:    "MinPatch",
			opts:    main.Options{Min: main.LevelPatch},
			modules: modules[:2],
			want: table(
				"SOURCE  NAME              CURRENT  LATEST   LEVEL",
				"go      example.com/a     v1.2.3   v1.2.4   patch",
				"go      golang.org/x/mod  v0.42.0  v0.43.0  minor",
			),
		},
		{
			name:    "MinMinor",
			opts:    main.Options{Min: main.LevelMinor},
			tools:   tools,
			modules: modules,
			want: table(
				"SOURCE  NAME              CURRENT     LATEST      LEVEL",
				"go      golang.org/x/mod  v0.42.0     v0.43.0     minor",
				"mise    java              temurin-21  temurin-25  other",
				"mise    node              24.11.0     26.1.0      major",
				"mise    usage             7.1.5       7.2.0       minor",
			),
		},
		{
			name:    "MinMajor",
			opts:    main.Options{Min: main.LevelMajor},
			tools:   tools,
			modules: modules,
			want: table(
				"SOURCE  NAME  CURRENT     LATEST      LEVEL",
				"mise    java  temurin-21  temurin-25  other",
				"mise    node  24.11.0     26.1.0      major",
			),
		},
		{
			name:    "Filtered",
			opts:    main.Options{Min: main.LevelMajor, Check: true},
			modules: modules,
		},
		{
			name: "Nothing",
			opts: main.Options{Check: true},
		},
		{
			name:    "Check",
			opts:    main.Options{Check: true},
			tools:   tools[:1],
			want:    table("SOURCE  NAME   CURRENT  LATEST  LEVEL", "mise    usage  7.1.5    7.2.0   minor"),
			wantErr: main.ErrOutdated,
		},
	}
	for _, tc := range tests {
		tt.Run(tc.name, func(tt *testing.T) {
			tt.Parallel()
			t := check.T(tt).MustAll()
			w := newWorld(tc.tools, tc.modules)
			var out bytes.Buffer

			err := main.NewApp(w, &out).Report(tc.opts)
			t.Err(err, tc.wantErr)
			t.Equal(out.String(), tc.want)
		})
	}
}

func TestApp_Report_Errors(tt *testing.T) {
	tt.Parallel()

	tools := []main.Update{{Name: "usage", Current: "7.1.5", Latest: "7.2.0"}}

	tests := []struct {
		name    string
		prepare func(*world)
		want    string
	}{
		{
			name:    "Mise",
			prepare: func(w *world) { w.MiseToolsFunc.PushReturn(nil, errMise) },
			want:    "^mise: stub mise error$",
		},
		{
			name:    "Go",
			prepare: func(w *world) { w.GoModulesFunc.PushReturn(nil, errGo) },
			want:    "^go: stub go error$",
		},
	}
	for _, tc := range tests {
		tt.Run(tc.name, func(tt *testing.T) {
			tt.Parallel()
			t := check.T(tt).MustAll()
			w := newWorld(tools, nil)
			tc.prepare(w)
			var out bytes.Buffer

			err := main.NewApp(w, &out).Report(main.Options{})
			t.Match(err, tc.want)
			t.Equal(out.String(), "")
		})
	}
}
