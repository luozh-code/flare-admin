package clientset

import (
	"flare-admin/ecode"
	"os"
	"sync"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	// key: {clusterType}_{clusterName} value: Clientset
	clientsetMap map[string]*kubernetes.Clientset
	lock         sync.Mutex
)

func init() {
	clientsetMap = make(map[string]*kubernetes.Clientset)
}

func BuildMapKey(clusterType, clusterName string) string {
	return clusterType + "_" + clusterName
}

func DeleteMapKey(key string) error {
	if _, ok := clientsetMap[key]; !ok {
		return ecode.ErrClusterNotExists
	}
	delete(clientsetMap, key)
	return nil
}

func AddClientsetFromFile(clusterType, clusterName string, contextFilePath string) (string, error) {
	if _, err := os.Stat(contextFilePath); err != nil {
		return "", err
	}
	content, _ := os.ReadFile(contextFilePath)

	return AddClientsetFromBytes(clusterName, clusterType, content)
}

func AddClientsetFromBytes(clusterType, clusterName string, kubeconfig []byte) (string, error) {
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
	lock.Lock()
	defer lock.Unlock()
	clientsetMap[BuildMapKey(clusterType, clusterName)] = cs
	return versionInfo.String(), nil
}

func GetClientset(key string) (*kubernetes.Clientset, error) {
	cs, ok := clientsetMap[key]

	if !ok {
		// 说明从来没有在这个name上load过
		return nil, ecode.ErrClusterNotExists
	}
	return cs, nil
}
