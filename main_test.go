package main

import (
	"flag"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/gruntwork-io/git-xargs/cmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli"
)

func TestResolveVersion(t *testing.T) {
	installedBuild := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.5"}}
	for _, test := range []struct {
		name           string
		releaseVersion string
		buildInfo      *debug.BuildInfo
		want           string
	}{
		{name: "release version overrides module version", releaseVersion: "v1.2.3", buildInfo: installedBuild, want: "v1.2.3"},
		{name: "installed module version", buildInfo: installedBuild, want: "v0.1.5"},
		{name: "local build", buildInfo: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, want: "(devel)"},
		{name: "empty module version", buildInfo: &debug.BuildInfo{}, want: "(devel)"},
		{name: "missing build info", want: "(devel)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, resolveVersion(test.releaseVersion, test.buildInfo))
		})
	}
}

func TestSetupApp(t *testing.T) {
	app := setupApp()
	assert.NotNil(t, app)
}

func TestGitXargsShowsVersion(t *testing.T) {
	app := setupApp()
	var stdout strings.Builder
	app.Writer = &stdout

	err := app.Run([]string{"git-xargs", "--version"})

	require.NoError(t, err)
	assert.Equal(t, "git-xargs version "+app.Version+"\n", stdout.String())
}

func TestGitXargsShowsHelpTextForEmptyArgs(t *testing.T) {
	app := setupApp()

	// Capture the app's stdout
	var stdout strings.Builder
	app.Writer = &stdout

	emptyFlagSet := flag.NewFlagSet("git-xargs-test", flag.ContinueOnError)
	emptyTestContext := cli.NewContext(app, emptyFlagSet, nil)

	err := cmd.RunGitXargs(emptyTestContext)

	// Make sure we see the help text
	assert.NoError(t, err)
	assert.Contains(t, stdout.String(), app.Description)
}
