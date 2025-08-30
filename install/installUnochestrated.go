// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig
package install

import (
	"archive/tar"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/Masterminds/sprig"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/fatih/color"
	"github.com/zfz-725/kubedig-client/utils"
	"golang.org/x/mod/semver"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content/file"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
)

//go:embed templates/configTemplate.yaml
var kubeDigConfig string

//go:embed templates/kubedig.service
var kubedigServiceFile string

//go:embed templates/composeTemplate.yaml
var kubedigcomposeTemplate string

const (
	PodmanRuntime            = "podman"
	DockerRuntime            = "docker"
	SystemdRuntime           = "systemd"
	RemoteHost               = "docker.io"
	ImageName                = "kubedig/kubedig-systemd"
	DefaultComposeFile       = "./docker-compose.yaml"
	DefaultSystemdFileConfig = "kubedig-systemd.json"
	ConfigPath               = "/opt/kubedig/kubedig.yaml"
	DockerHubURL             = "https://hub.docker.com/v2/repositories/kubedig/kubedig-systemd/tags/"
)

var (
	DefaultSystemdFile string
)

type Config struct {
	HostVisibility            string `json:"hostVisibility"`
	EnableKubeDigHostPolicy bool   `json:"enableKubeDigHostPolicy"`
}

type KubeDigConfig struct {
	KubeDigTag                string
	KubeDigInitImage          string
	KubeDigImage              string
	ImagePullPolicy             string
	Hostname                    string
	KubeDigVisibility         string `json:"visibility"`
	KubeDigHostVisibility     string `json:"hostVisibility"`
	EnableKubeDigHostPolicy   bool   `json:"enableKubeDigHostPolicy"`
	EnableKubeDigPolicy       bool   `json:"enableKubeDigPolicy"`
	KubeDigFilePosture        string `json:"defaultFilePosture"`
	KubeDigNetworkPosture     string `json:"defaultNetworkPosture"`
	KubeDigCapPosture         string `json:"defaultCapabilitiesPosture"`
	KubeDigHostFilePosture    string `json:"hostDefaultFilePosture"`
	KubeDigHostNetworkPosture string `json:"hostDefaultNetworkPosture"`
	KubeDigHostCapPosture     string `json:"hostDefaultCapabilitiesPosture"`
	EnableKubeDigVm           bool   `json:"enableKubeDigVm"`
	KubeDigAlertThrottling    bool   `json:"alertThrottling"`
	KubeDigMaxAlertsPerSec    int    `json:"maxAlertPerSec"`
	KubeDigThrottleSec        int    `json:"throttleSec"`
	ComposeCmd                  string
	ComposeVersion              string
	AgentName                   string
	PackageName                 string
	ServiceName                 string
	AgentDir                    string
	ConfigFilePath              string
	ServiceTemplateString       string
	KubeDigPort               string
	ConfigTemplateString        string
	Mode                        utils.VMMode
	ORASClient                  *auth.Client
	PlainHTTP                   bool
	UserConfigPath              string
	SecureContainers            bool
}

type TagResponse struct {
	Results []struct {
		Name string `json:"name"`
	} `json:"results"`
	Next string `json:"next"`
}

func createDefaultConfigPath() (string, error) {
	configPath, err := utils.GetDefaultConfigPath()
	if err != nil {
		return "", err
	}

	_, err = os.Stat(configPath)
	// return all errors expect if given path does not exist
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	err = os.MkdirAll(configPath, os.ModeDir|os.ModePerm)
	if err != nil {
		return "", err
	}

	return configPath, nil
}
func (config *KubeDigConfig) DeployKAdocker() error {
	_, err := config.ValidateEnv()
	if err != nil {
		return err
	}
	fmt.Printf("ℹ️\tInstalling KubeDig as a docker container")
	configPath, err := createDefaultConfigPath()
	if err != nil {
		return err
	}
	// initialize sprig for templating
	sprigFuncs := sprig.GenericFuncMap()

	// write compose file
	composeFilePath, err := utils.CopyOrGenerateFile(config.UserConfigPath, configPath, "docker-compose.yaml", sprigFuncs, kubedigcomposeTemplate, config)
	if err != nil {
		return err
	}

	args := []string{"-f", composeFilePath, "--profile", "kubedig", "up", "-d"}
	// need these flags for diagnosis
	if semver.Compare(config.ComposeVersion, utils.MinDockerComposeWithWaitSupported) >= 0 {
		args = append(args, "--wait", "--wait-timeout", "60")
	}
	// run compose command
	_, err = utils.ExecComposeCommand(true, false, config.ComposeCmd, args...)
	if err != nil {
		// cleanup volumes
		_, volDelErr := utils.ExecDockerCommand(true, false, "docker", "volume", "rm", "kubedig-init-vol")
		if volDelErr != nil {
			fmt.Println("Error while removing volumes:", volDelErr.Error())
		}

		return err
	}

	return nil
}

func fetchTags() ([]string, error) {
	tags := []string{}
	url := DockerHubURL

	for url != "" {
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		var tagResp TagResponse
		if err := json.NewDecoder(resp.Body).Decode(&tagResp); err != nil {
			return nil, err
		}

		for _, tag := range tagResp.Results {
			tags = append(tags, tag.Name)
		}
		url = tagResp.Next
	}

	return tags, nil
}

func findLatestTag(tags []string) string {
	type tagVersion struct {
		original string
		version  float64
	}

	var versions []tagVersion

	for _, tag := range tags {
		parts := strings.Split(tag, "_")
		if len(parts) == 0 {
			continue
		}

		versionStr := parts[0]
		versionParts := strings.Split(versionStr, ".")

		// Convert version to a float (e.g., 1.5.2 → 1.52)
		if len(versionParts) >= 2 {
			major, _ := strconv.Atoi(versionParts[0])
			minor, _ := strconv.Atoi(versionParts[1])
			patch := 0
			if len(versionParts) > 2 {
				patch, _ = strconv.Atoi(versionParts[2])
			}

			floatVersion, _ := strconv.ParseFloat(fmt.Sprintf("%d.%d%d", major, minor, patch), 64)
			versions = append(versions, tagVersion{original: versionStr, version: floatVersion})
		}
	}

	sort.Slice(versions, func(i, j int) bool {
		return versions[i].version > versions[j].version
	})

	// Return the highest version tag
	if len(versions) > 0 {
		return versions[0].original
	}
	return ""
}
func (config *KubeDigConfig) DeployKASystemd() error {
	// Download and install agents
	fmt.Printf("ℹ️\tInstalling KubeDig as a systemd service\n")
	err := config.SystemdInstall()
	if err != nil {
		fmt.Printf("ℹ️\tInstallation failed!! Error: %s.\nCleaning up downloaded assets...\n", err.Error())
		utils.Deletedir(utils.DownloadDir)
		RemoveSystemd() // #nosec G104
		return err
	}

	// Start services

	err = utils.StartSystemdService(config.ServiceName)
	if err != nil {
		fmt.Printf("failed to start service %s: %s\n", config.ServiceName, err.Error())
		return err
	}

	fmt.Printf("🥳\tKubeDig installed successfully.\n")

	fmt.Printf("Cleaning up downloaded assets...\n")
	utils.Deletedir(utils.DownloadDir)
	return nil
}

func DetectRuntimes() []string {
	runtimes := []string{}
	if _, err := exec.LookPath("podman"); err == nil {
		runtimes = append(runtimes, PodmanRuntime)
	}
	if _, err := exec.LookPath("docker"); err == nil {
		runtimes = append(runtimes, DockerRuntime)
	}
	return runtimes
}

func DetectArchitecture() (string, error) {
	arch := runtime.GOARCH
	switch arch {
	case "amd64":
		return "amd64", nil
	case "arm64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("unsupported architecture: %s", arch)
	}
}
func (config *KubeDigConfig) SystemdInstall() error {
	btfPresent, err := verifyBTF()
	// BTF not present, we need to fail
	if err != nil {
		return fmt.Errorf("failed to look for BTF info: %s", err.Error())
	} else if !btfPresent {
		return fmt.Errorf("\n⚠️\tBTF info not found.")
	}

	err = utils.StopSystemdService(config.ServiceName, true, false)
	if err != nil {
		fmt.Printf("⚠️\tFailed to stop existing systemd service %s: %s\n", config.ServiceName, err.Error())
	}

	fmt.Printf("ℹ️\tDownloading Agent - %s | Image - %s\n", config.AgentName, config.KubeDigImage)
	packageMeta := utils.SplitLast(config.KubeDigImage, ":")

	err = config.installAgent(config.AgentName, packageMeta[0], packageMeta[1])
	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Printf("😄\t%s version %s downloaded successfully\n", config.AgentName, utils.SplitLast(packageMeta[1], "_")[0])

	err = config.placeServiceFiles()
	if err != nil {
		fmt.Println(err)
		return err
	}
	sprigFuncs := sprig.GenericFuncMap()
	// copy config file
	_, err = utils.CopyOrGenerateFile(config.UserConfigPath, config.AgentDir, config.ConfigFilePath, sprigFuncs, config.ConfigTemplateString, config)
	if err != nil {
		return err
	}

	fmt.Printf("😄\tKubedig service files placed successfully\n")

	return nil
}
func verifyBTF() (bool, error) {
	btfPath := "/sys/kernel/btf/vmlinux"

	// Check if the file exists
	if _, err := os.Stat(btfPath); err == nil {
		// btf present
		return true, nil
	} else if os.IsNotExist(err) {
		return false, nil
	} else {
		return false, err
	}
}

func SetKAConfig(installOptions *Options) (*KubeDigConfig, error) {
	config := new(KubeDigConfig)
	var err error
	if len(installOptions.KubeDigTag) == 0 {
		tags, err := fetchTags()
		if err != nil {
			return config, fmt.Errorf("Error fetching tags:%s", err.Error())
		}
		latestTag := findLatestTag(tags)
		arch, err := DetectArchitecture()
		if err != nil {
			return nil, err
		}
		tagName := fmt.Sprintf("%s_%s-%s", latestTag, "linux", arch)
		config.KubeDigTag = tagName
	}
	if installOptions.VmMode == utils.VMMode_Docker {
		if installOptions.InitImage == "" {
			if installOptions.KubeDigTag != "" {
				config.KubeDigInitImage = utils.DefaultKubeDigInitImage + ":" + installOptions.KubeDigTag
			} else {
				config.KubeDigInitImage = utils.DefaultKubeDigInitImage + ":" + utils.DefaultDockerTag
			}
		} else {
			config.KubeDigInitImage = installOptions.InitImage
		}
		if installOptions.KubedigImage == "" {
			if installOptions.KubeDigTag != "" {
				config.KubeDigImage = utils.DefaultKubeDigImage + ":" + installOptions.KubeDigTag
			} else {
				config.KubeDigImage = utils.DefaultKubeDigImage + ":" + utils.DefaultDockerTag
			}
		} else {
			config.KubeDigImage = installOptions.KubedigImage
		}
	}
	if installOptions.VmMode == utils.VMMode_Systemd {
		if installOptions.KubedigImage == "" {
			if installOptions.KubeDigTag != "" {
				config.KubeDigImage = utils.DefaultKubeDigSystemdImage + ":" + installOptions.KubeDigTag
			} else {
				config.KubeDigImage = utils.DefaultKubeDigSystemdImage + ":" + config.KubeDigTag
			}
		} else {
			config.KubeDigImage = installOptions.KubedigImage
		}
		config.AgentName = "kubedig"
		config.ServiceName = "kubedig.service"
		config.AgentDir = utils.KAconfigPath
		config.ServiceTemplateString = kubedigServiceFile
		config.ConfigTemplateString = kubeDigConfig
	}
	config.ImagePullPolicy = installOptions.ImagePullPolicy
	config.Hostname, err = os.Hostname()
	if err != nil {
		fmt.Println(color.YellowString("Failed to get hostname", err.Error()))
	}
	config.Mode = installOptions.VmMode
	config.KubeDigPort = utils.KubeDigPort
	// config.HostDefaultFilePosture = installOptions.HostDefaultFilePosture
	config.KubeDigAlertThrottling = installOptions.AlertThrottling
	config.KubeDigMaxAlertsPerSec = installOptions.MaxAlertPerSec
	config.KubeDigThrottleSec = installOptions.ThrottleSec

	config.KubeDigVisibility = installOptions.Visibility
	if config.KubeDigVisibility == "" {
		config.KubeDigVisibility = "process,network"
	}

	config.KubeDigHostVisibility = installOptions.HostVisibility
	if config.KubeDigHostVisibility == "" {
		config.KubeDigHostVisibility = "process,network"
	}
	config.KubeDigFilePosture = utils.GetDefaultPosture(installOptions.Audit, installOptions.Block, "file")
	config.KubeDigNetworkPosture = utils.GetDefaultPosture(installOptions.Audit, installOptions.Block, "network")
	config.KubeDigCapPosture = utils.GetDefaultPosture(installOptions.Audit, installOptions.Block, "capabilities")

	//======= Host Default Postures ========//
	config.KubeDigHostFilePosture = utils.GetDefaultPosture(installOptions.HostAudit, installOptions.HostBlock, "file")
	config.KubeDigHostNetworkPosture = utils.GetDefaultPosture(installOptions.HostAudit, installOptions.HostBlock, "network")
	config.KubeDigHostCapPosture = utils.GetDefaultPosture(installOptions.HostAudit, installOptions.HostBlock, "capabilities")
	config.SecureContainers = installOptions.SecureContainers
	config.ConfigFilePath = "kubedig.yaml"

	return config, nil
}
func (config *KubeDigConfig) installAgent(agentName, agentRepo, agentTag string) error {
	fileName, err := config.downloadAgent(agentName, agentRepo, agentTag)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	err = extractAgent(fileName)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	return nil
}
func (config *KubeDigConfig) placeServiceFiles() error {
	// initialize sprig for templating
	sprigFuncs := sprig.GenericFuncMap()
	_, err := utils.CopyOrGenerateFile("", utils.SystemdDir, config.ServiceName, sprigFuncs, config.ServiceTemplateString, interface{}(nil))
	if err != nil {
		return err
	}
	return nil
}

// extractAgent extracts agent tar
func extractAgent(fileName string) error {
	file, err := os.Open(filepath.Clean(fileName))
	if err != nil {
		fmt.Println("Error opening file:", fileName, err)
		return err
	}
	defer file.Close()

	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		fmt.Println("Error creating gzip reader:", err)
		return err
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error reading tar header:", err)
			return err
		}
		if header.Typeflag == tar.TypeDir {
			continue
		}
		rootDir := "/"
		// Sanitize the path to prevent directory traversal
		destPath := filepath.Clean(filepath.Join(rootDir, header.Name)) // #nosec G305
		// Ensure the file is within the intended root directory
		if strings.Contains(destPath, "..") {
			return fmt.Errorf("illegal file path: %s", destPath)
		}

		// Create parent directories
		err = os.MkdirAll(filepath.Dir(destPath), 0755) // #nosec G301
		if err != nil {
			return err
		}

		file, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(file, tarReader) // #nosec G110
		if err != nil {
			return err
		}

		// Preserve executable permission
		if header.Mode&0111 != 0 {
			err := os.Chmod(destPath, 0755) // #nosec G302
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// downloadAgent downloads agents as OCI artifiacts
func (config *KubeDigConfig) downloadAgent(agentName, agentRepo, agentTag string) (string, error) {
	fs, err := file.New(utils.DownloadDir)
	if err != nil {
		return "", err
	}
	defer fs.Close()
	// 1. Connect to a remote repository
	ctx := context.Background()
	repo, err := remote.NewRepository(utils.DefaultDockerRegistry + "/" + agentRepo)
	if err != nil {
		return "", err
	}

	_, err = oras.Copy(ctx, repo, agentTag, fs, agentTag, oras.DefaultCopyOptions)
	if err != nil {
		return "", err
	}

	filepath := path.Join(utils.DownloadDir, agentName+"_"+agentTag+".tar.gz")
	return filepath, nil
}
func (installOptions *KubeDigConfig) ValidateEnv() (string, error) {
	_, err := exec.LookPath("docker")
	if err != nil {
		return "", fmt.Errorf("Error while looking for docker. Err: %s. Please install docker %s+.", err.Error(), utils.MinDockerVersion)
	}

	serverVersionCmd := exec.Command("docker", "version", "-f", "{{.Server.Version}}")
	serverVersion, err := serverVersionCmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return "", errors.New(string(exitErr.Stderr))
		}
		return "", err
	}

	serverVersionStr := strings.TrimSpace(string(serverVersion))
	if serverVersionStr != "" {
		if serverVersionStr[0] != 'v' {
			serverVersionStr = "v" + serverVersionStr
		}

		if semver.Compare(serverVersionStr, utils.MinDockerVersion) < 0 {
			return "", fmt.Errorf("docker version %s not supported", serverVersionStr)
		}
	}

	composeCmd, composeVersion, err := utils.GetComposeCommand()
	if err != nil {
		return "", fmt.Errorf("Error: %s. Please install docker-compose %s+", err.Error(), utils.MinDockerComposeVersion)
	}
	installOptions.ComposeCmd = composeCmd
	installOptions.ComposeVersion = composeVersion

	return fmt.Sprintf("Using %s version %s\n", composeCmd, composeVersion), nil
}

func CheckAndRemoveKAVmInstallation() bool {
	filePath := utils.SystemdDir + "kubedig.service"
	if _, err := os.Stat(filePath); err == nil {
		// found service file means we have agents as systemd service
		fmt.Printf("ℹ️\tFound kubedig in systemd mode\n")
		err = RemoveSystemd()
		if err != nil {
			return true
		}
		return true
	} else if !os.IsNotExist(err) {
		fmt.Printf("Error checking service file %s: %v", filePath, err)
	}
	var cfg KubeDigConfig
	// check for docker containers
	_, err := cfg.ValidateEnv()
	if err == nil {
		contianerID, err := getContainerIDByName("kubedig")
		if err != nil {
			fmt.Printf("ℹ️\t\nUnable to look for containers")
		}
		if contianerID != "" {
			fmt.Printf("ℹ️\tFound kubedig in docker mode\n")
			err = stopAndDeleteContainerByID(contianerID)
			if err != nil {
				fmt.Printf("error delete kuberamor container %s", err.Error())
			}
			return true
		}

	}
	return false
}

func RemoveSystemd() error {
	err := utils.StopSystemdService("kubedig.service", false, true)
	if err != nil {
		fmt.Printf("\nℹ️\terror stopping %s: %s", "kubedig.service", err)
		return err
	}
	utils.Deletedir(utils.KAconfigPath)
	return nil
}
func getContainerIDByName(containerName string) (string, error) {
	ctx := context.Background()

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return "", err
	}

	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return "", err
	}

	for _, c := range containers {
		for _, name := range c.Names {
			if strings.TrimPrefix(name, "/") == containerName {
				return c.ID, nil
			}
		}
	}
	return "", nil // not found
}
func stopAndDeleteContainerByID(containerID string) error {

	configPath, err := utils.GetDefaultConfigPath()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	composeFilePath := filepath.Join(configPath, "docker-compose.yaml")
	composeExist := false
	_, err = os.Stat(composeFilePath)
	if err == nil {
		composeExist = true
	} else if os.IsNotExist(err) {
		// for handling cases when users might have deleted the docker compose file
		// but agent containers are left running
		composeExist = false
	} else {
		return err
	}
	if composeExist {
		composeCmd, composeVersion, err := utils.GetComposeCommand()
		if err != nil {
			return err
		}
		fmt.Printf("Using %s version %s\n", composeCmd, composeVersion)

		_, err = utils.ExecComposeCommand(true, false, composeCmd,
			"-f", composeFilePath, "--profile", "kubedig", "down",
			"--volumes")
		if err != nil {
			return fmt.Errorf("error: %s", err.Error())
		}
	} else {
		fmt.Printf("compose not found but container found")
		ctx := context.Background()

		cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if err != nil {
			return err
		}

		if err := cli.ContainerStop(ctx, containerID, container.StopOptions{}); err != nil {
			return err
		}

		if err := cli.ContainerRemove(ctx, containerID, container.RemoveOptions{}); err != nil {
			return err
		}
	}

	return nil
}
