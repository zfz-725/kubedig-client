package utils

type VMMode string

const (
	VMMode_Docker  VMMode = "docker"
	VMMode_Systemd VMMode = "systemd"

	MinDockerVersion                  = "v19.0.3"
	MinDockerComposeVersion           = "v1.27.0"
	MinDockerComposeWithWaitSupported = "v2.17.0"
	DefaultConfigPathDirName          = ".kubedig-config"
	DefaultDockerTag                  = "stable"
	//systemd path
	DownloadDir           string = "/tmp/kubedig-downloads/"
	SystemdDir            string = "/usr/lib/systemd/system/"
	KubeDigPort                = "32767"
	DefaultDockerRegistry        = "docker.io"
	// KubeDig related image/image registries are fixed as of now
	DefaultKubeDigRepo                = "kubedig"
	DefaultKubeDigImage               = "kubedig/kubedig"
	DefaultKubeDigInitImage           = "kubedig/kubedig-init"
	DefaultKubeDigSystemdImage        = "kubedig/kubedig-systemd"
	KAconfigPath                 string = "/opt/kubedig/"
)
