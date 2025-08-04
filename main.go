package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
	"jirago/utils"
)

type BoardConfig struct {
	ProjectKey string   `yaml:"projectKey"`
	Pwd        string   `yaml:"pwd"`
	IssueType  string   `yaml:"issueType"`
	Status     []string `yaml:"status"`
}

type Config struct {
	Boards map[string]BoardConfig `yaml:"boards"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func main() {
	run()
}

func run() {
	jiraToken := os.Getenv("JIRA_API_TOKEN")
	if jiraToken == "" {
		utils.LogError("JIRA_API_TOKEN is not set.")
	}

	investigationDir := flag.String("i", "", "Path to investigation directory")
	boardKey := flag.String("c", "", "Board config key to use (e.g. TEST1)")

	flag.Parse()

	if *investigationDir == "" {
		log.Fatal("Please provide investigation directory path with -i")
	}
	if *boardKey == "" {
		log.Fatal("Please provide board key with -c")
	}

	// Load your single config file - you can make this path configurable or fixed
	configPath := filepath.Join(os.Getenv("HOME"), ".config", "jira-go", "config.yml")
	config, err := LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	boardCfg, ok := config.Boards[*boardKey]
	if !ok {
		log.Fatalf("Board key %s not found in config", *boardKey)
	}

	// Expand ~ in pwd path
	configFilePath := boardCfg.Pwd
	if configFilePath[:2] == "~/" {
		configFilePath = filepath.Join(os.Getenv("HOME"), configFilePath[2:])
		configFilePath = fmt.Sprintf("-c %s", configFilePath)
	}

	fmt.Printf("Using config for board %s\nProjectKey: %s\nIssueType: %s\nConfig file: %s\n",
		*boardKey, boardCfg.ProjectKey, boardCfg.IssueType, configFilePath)

	jiraDir := filepath.Join(*investigationDir, "jira")
	epicFile := filepath.Join(jiraDir, "epic.md")

	var epicKey, epicTitle string

	// Create Epic
	if _, err := os.Stat(epicFile); err == nil {
		utils.LogInfo("Creating epic in JIRA ...")
		epicTitle = utils.CapitalizeWords(utils.FormatTitle(filepath.Base(*investigationDir)))

		cmd := fmt.Sprintf(`jira epic create -n"%s" -s"%s" --template "%s" --no-input %s`, epicTitle, epicTitle, epicFile, configFilePath)
		utils.LogInfo("Executing: " + cmd)

		output, err := utils.RunCommand(cmd)
		if err != nil {
			utils.LogError(fmt.Sprintf("Failed to create epic: %v\nOutput: %s", err, output))
		}

		epicKey = utils.ExtractJiraEpicKey(output)
		utils.LogInfo(fmt.Sprintf("Epic %s - %s created!", epicTitle, epicKey))
	} else {
		utils.LogInfo("No epic.md file found, skipping epic creation.")
	}

	// Create Stories
	utils.LogInfo("Creating Stories ...")
	files, err := os.ReadDir(jiraDir)
	if err != nil {
		log.Fatalf("Failed to read jira directory: %v", err)
	}

	for _, file := range files {
		if file.IsDir() || file.Name() == "epic.md" {
			continue
		}

		storyTitle := utils.CapitalizeWords(utils.FormatTitle(utils.StripExtension(file.Name())))
		storyFile := filepath.Join(jiraDir, file.Name())

		utils.LogInfo("Creating story " + storyTitle + " ...")

		storyCmd := fmt.Sprintf(`jira issue create -tTask -s"%s" --template "%s" --no-input %s`, storyTitle, storyFile, configFilePath)
		if epicKey != "" {
			storyCmd += fmt.Sprintf(" -P%s", epicKey)
		}

		output, err := utils.RunCommand(storyCmd)
		if err != nil {
			utils.LogError(fmt.Sprintf("Failed to create story: %v\nOutput: %s", err, output))
		}

		if epicKey != "" {
			utils.LogInfo(fmt.Sprintf("Created story %s in epic %s - %s!", storyTitle, epicTitle, epicKey))
		} else {
			utils.LogInfo(fmt.Sprintf("Created story %s", storyTitle))
		}
	}

	if epicKey != "" {
		utils.LogInfo("Epic created!")
	}

	utils.LogInfo("Done!")
}
