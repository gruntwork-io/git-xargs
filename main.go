package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/gruntwork-io/git-xargs/cmd"
	"github.com/gruntwork-io/git-xargs/common"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"
)

// VERSION is set at build time using -ldflags parameters. For example, .github/workflows/ci.yml sets this flag
// to the Git tag when building release binaries:
//
// go build -ldflags "-X main.VERSION=v1.2.3"
//
// For more info, see: http://stackoverflow.com/a/11355611/483528
var VERSION string

func resolveVersion(releaseVersion string, buildInfo *debug.BuildInfo) string {
	if releaseVersion != "" {
		return releaseVersion
	}
	if buildInfo != nil && buildInfo.Main.Version != "" {
		return buildInfo.Main.Version
	}
	return "(devel)"
}

var LogLevelFlag = cli.StringFlag{
	Name:  "loglevel",
	Value: logrus.InfoLevel.String(),
}

// initCli initializes the CLI app before any command is actually executed. This function will handle all the setup
// code, such as setting up the logger with the appropriate log level.
func initCli(cliContext *cli.Context) error {
	// Set logging level
	logLevel := cliContext.String(LogLevelFlag.Name)
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		return err
	}
	logrus.SetLevel(level)
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	return nil
}

func setupApp() *cli.App {
	app := cli.NewApp()

	// Override the CLI FlagEnvHinter, so it only returns the Usage text of the Flag and doesn't append the envVar text. Original func https://github.com/urfave/cli/blob/master/flag.go#L652
	cli.FlagEnvHinter = func(envVar, str string) string {
		return str
	}

	app.Name = "git-xargs"
	app.Usage = "Make updates across multiple Github repositories with a single command"
	app.Author = "Gruntwork <www.gruntwork.io>"

	app.Description = "git-xargs is a command-line tool (CLI) for making updates across multiple Github repositories with a single command."

	buildInfo, _ := debug.ReadBuildInfo()
	app.Version = resolveVersion(VERSION, buildInfo)

	app.EnableBashCompletion = true

	app.Before = initCli

	app.Flags = []cli.Flag{
		LogLevelFlag,
		common.GenericGithubOrgFlag,
		common.GenericDraftPullRequestFlag,
		common.GenericDryRunFlag,
		common.GenericSkipPullRequestFlag,
		common.GenericSkipArchivedReposFlag,
		common.GenericRepoFlag,
		common.GenericRepoFileFlag,
		common.GenericBranchFlag,
		common.GenericBaseBranchFlag,
		common.GenericCommitMessageFlag,
		common.GenericPullRequestTitleFlag,
		common.GenericPullRequestDescriptionFlag,
		common.GenericPullRequestReviewersFlag,
		common.GenericPullRequestTeamReviewersFlag,
		common.GenericSecondsToWaitFlag,
		common.GenericMaxPullRequestRetriesFlag,
		common.GenericSecondsToWaitWhenRateLimitedFlag,
		common.GenericMaxConcurrentClonesFlag,
		common.GenericNoSkipCIFlag,
		common.GenericKeepClonedRepositoriesFlag,
	}

	app.Action = cmd.RunGitXargs

	return app
}

// main should only setup the CLI flags and help texts.
func main() {
	if err := setupApp().Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		os.Exit(1)
	}
}
