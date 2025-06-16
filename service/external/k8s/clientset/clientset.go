package clientset

import (
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"os"
)

var (
	Map map[string]*kubernetes.Clientset
)

func init() {
	Map = make(map[string]*kubernetes.Clientset)
}

func AddClientsetFromFile(clusterName string, contextFilePath string) (string, error) {
	if _, err := os.Stat(contextFilePath); err != nil {
		return "", err
	}
	content, _ := os.ReadFile(contextFilePath)

	return AddClientsetFromBytes(clusterName, content)
}

func AddClientsetFromBytes(clusterName string, kubeconfig []byte) (string, error) {
	cfg, err := clientcmd.RESTConfigFromKubeConfig(kubeconfig)
	if err != nil {
		return "", err
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return "", err
	}
	// 获取集群版本
	versionInfo, err := cs.ServerVersion()
	if err != nil {
		return "", err
	}
	Map[clusterName] = cs
	return versionInfo.String(), nil
}
