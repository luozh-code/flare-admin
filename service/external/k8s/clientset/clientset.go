package clientset

import (
	"flare-admin/ecode"
	"os"
	"sync"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// 这里的设计就是一坨。理论上这个包应该依赖dao包，因为如果clientMap中缺少某个集群的clientset，就需要从数据库中load。
// 但是我担心依赖dao包之后产生的奇怪的循环依赖问题，因此放弃了更改。
// 如果按照现状设计，就会导致service层非常难受，因为随时需要校验某个集群的clientset是否存在。

// 不够好原因主要是，本package本来想做成不依赖于其他package的模式，但是却因为其他package的行为对clientsetMap做写入操作。
// 一种不太优雅的解决方案是，每次操作一个集群之前，调用某个函数，该函数会从数据库中尝试load信息，如果load成功了，才允许后续的操作。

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

func AddClientsetFromBytesByKey(key string, kubeconfig []byte) (string, error) {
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
	clientsetMap[key] = cs
	return versionInfo.String(), nil
}

func AddClientsetFromBytes(clusterType, clusterName string, kubeconfig []byte) (string, error) {
	return AddClientsetFromBytesByKey(BuildMapKey(clusterType, clusterName), kubeconfig)
}

func GetClientset(key string) (*kubernetes.Clientset, error) {
	cs, ok := clientsetMap[key]

	if !ok {
		// 说明从来没有在这个name上load过
		return nil, ecode.ErrClusterNotExists
	}
	return cs, nil
}
