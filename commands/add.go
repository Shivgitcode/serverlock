package commands

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/fsnotify/fsnotify"
	"github.com/go-git/go-git/v5"
	"github.com/shivgitcode/sl/internals"
	"github.com/spf13/viper"
)

type Config struct{
	KeysRepo string `mapstructure:"keysRepo"`
	LocalKeyDir string `mapstructure:"localKeyDir"`
}

func AddConfig(values []string) {
	addCommand := flag.NewFlagSet("add", flag.ExitOnError)
	err := addCommand.Parse(values)
	internals.Check(err)

	rest := addCommand.Args()
	if len(rest) == 0 {
		color.Red("Missing GitHub repo URL")
		return
	}

	repoURL := rest[0]

	dir, configPath := internals.ConfigFilePath()
	keysDir := filepath.Join(dir, "keys")

	fmt.Println("Config:", configPath)
	fmt.Println("Keys dir:", keysDir)

	// viper setup
	viper.SetConfigFile(configPath)
	viper.SetConfigType("json")

	// Load config if exists
	err = viper.ReadInConfig()
	if err != nil {
		color.Yellow("Config does not exist yet, will create new one.")
	}

	// Watch config
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		color.Yellow("Config updated, cleaning keys directory...")
		os.RemoveAll(keysDir)
	})

	// Validate URL
	if !strings.Contains(repoURL, "github.com") {
		color.Red("Invalid GitHub URL")
		return
	}

	// Save config
	viper.Set("keysRepo", repoURL)
	viper.Set("localKeyDir", keysDir)

	err = viper.WriteConfig()
	if err != nil {
		err = viper.WriteConfigAs(configPath)
	}
	internals.Check(err)

	// Remove previous cloned keys folder
	os.RemoveAll(keysDir)

	// Spinner
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " Cloning repository..."
	s.Color("cyan")
	s.Start()

	// Always clone without auth (no more repo visibility detection)
	_, err = git.PlainClone(keysDir, false, &git.CloneOptions{
		URL:      repoURL,
		Progress: os.Stdout,
	})

	s.Stop()
	internals.Check(err)

	color.Green("✓ Keys repository cloned successfully")
}
