package clipboard

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCommandForOS(t *testing.T) {
	noLookup := func(string) (string, error) { return "", errors.New("missing") }
	tests := []struct {
		name     string
		goos     string
		lookup   lookupFunc
		wantName string
		wantArgs []string
		wantErr  string
	}{
		{name: "windows", goos: "windows", lookup: noLookup, wantName: "clip.exe"},
		{name: "darwin", goos: "darwin", lookup: noLookup, wantName: "pbcopy"},
		{name: "linux wl-copy", goos: "linux", lookup: allFound, wantName: "wl-copy"},
		{name: "linux xclip", goos: "linux", lookup: only("xclip"), wantName: "xclip", wantArgs: []string{"-selection", "clipboard"}},
		{name: "linux xsel", goos: "linux", lookup: only("xsel"), wantName: "xsel", wantArgs: []string{"--clipboard", "--input"}},
		{name: "linux unsupported", goos: "linux", lookup: noLookup, wantErr: "no clipboard command found"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := commandForOS(test.goos, test.lookup)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("commandForOS() error = %v, want %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.name != test.wantName || strings.Join(got.args, " ") != strings.Join(test.wantArgs, " ") {
				t.Fatalf("commandForOS() = %#v, want name=%q args=%v", got, test.wantName, test.wantArgs)
			}
		})
	}
}

func TestWriteWithRunsCommandAndReportsBytes(t *testing.T) {
	var gotSpec commandSpec
	var gotText string
	calls := 0
	run := func(_ context.Context, spec commandSpec, text string) error {
		calls++
		gotSpec = spec
		gotText = text
		return nil
	}
	response, err := writeWith(context.Background(), WriteRequest{Text: "hello"}, "linux", only("xclip"), run)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || gotSpec.name != "xclip" || strings.Join(gotSpec.args, " ") != "-selection clipboard" {
		t.Fatalf("run called %d times with %#v", calls, gotSpec)
	}
	if gotText != "hello" || response.Bytes != len("hello") || response.Command != "xclip" {
		t.Fatalf("text = %q, response = %#v", gotText, response)
	}
}

func TestWriteWithCanceledContextDoesNotSpawn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	_, err := writeWith(ctx, WriteRequest{Text: "hello"}, "linux", only("xclip"), func(context.Context, commandSpec, string) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("error = %v, run called = %v", err, called)
	}
}

func TestWriteWithPropagatesRunError(t *testing.T) {
	want := errors.New("clipboard failed")
	_, err := writeWith(context.Background(), WriteRequest{Text: "hello"}, "windows", nil, func(context.Context, commandSpec, string) error {
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestAvailableFor(t *testing.T) {
	noEnv := func(string) string { return "" }
	wayland := func(name string) string {
		if name == "WAYLAND_DISPLAY" {
			return "wayland-0"
		}
		return ""
	}
	x11 := func(name string) string {
		if name == "DISPLAY" {
			return ":0"
		}
		return ""
	}
	tests := []struct {
		name   string
		goos   string
		getenv func(string) string
		lookup lookupFunc
		want   bool
	}{
		{name: "windows clip.exe", goos: "windows", getenv: noEnv, lookup: only("clip.exe"), want: true},
		{name: "windows clip", goos: "windows", getenv: noEnv, lookup: only("clip"), want: true},
		{name: "darwin pbcopy", goos: "darwin", getenv: noEnv, lookup: only("pbcopy"), want: true},
		{name: "darwin missing", goos: "darwin", getenv: noEnv, lookup: only(), want: false},
		{name: "linux wayland missing env", goos: "linux", getenv: noEnv, lookup: allFound, want: false},
		{name: "linux wayland", goos: "linux", getenv: wayland, lookup: only("wl-copy"), want: true},
		{name: "linux x11 xclip", goos: "linux", getenv: x11, lookup: only("xclip"), want: true},
		{name: "linux x11 xsel", goos: "linux", getenv: x11, lookup: only("xsel"), want: true},
		{name: "linux x11 missing", goos: "linux", getenv: x11, lookup: only(), want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := availableFor(test.goos, test.getenv, test.lookup); got != test.want {
				t.Fatalf("availableFor() = %v, want %v", got, test.want)
			}
		})
	}
}

func only(names ...string) lookupFunc {
	return func(name string) (string, error) {
		for _, candidate := range names {
			if candidate == name {
				return "/usr/bin/" + name, nil
			}
		}
		return "", errors.New("missing")
	}
}

func allFound(name string) (string, error) {
	return only("wl-copy", "xclip", "xsel")(name)
}
