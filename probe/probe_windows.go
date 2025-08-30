package probe

import "github.com/zfz-725/kubedig-client/k8s"

func printProbeResult(c *k8s.Client, o Options) error {
	isRunning, daemonsetStatus := isKubeDigRunning(c)
	if isRunning {
		return printWhenKubeDigIsRunningInK8s(c, o, daemonsetStatus)
	} else {
		return ErrKubeDigNotRunningOnK8s
	}
}
