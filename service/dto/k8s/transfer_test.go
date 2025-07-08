package k8s

import (
	"context"
	"flare-admin/http/model/k8sresource"
	"flare-admin/utils/test"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"testing"
)

func init() {
	logrus.SetLevel(logrus.DebugLevel)
}

func TestTransferPodModelToPod(t *testing.T) {
	podInfo := k8sresource.PodInfo{
		MetaData: k8sresource.Metadata{
			Name:        "test-pod",
			Namespace:   "default",
			Labels:      map[string]string{"app": "test"},
			Annotations: nil,
		},
		Spec: k8sresource.PodSpec{
			Containers: []k8sresource.Container{
				{
					Name:  "test-container",
					Image: "nginx:latest",
				},
			},
		},
	}
	require.Equal(t, "test-pod", podInfo.MetaData.Name)

	// p能否提交至Kubernetes集群呢？
	contextFileContent, err := test.LoadClusterConfig("cluster1.yaml")
	require.NoError(t, err)
	config, err := clientcmd.RESTConfigFromKubeConfig(contextFileContent)
	require.NoError(t, err)
	cs, err := kubernetes.NewForConfig(config)
	require.NoError(t, err)
	create, err := cs.CoreV1().Pods("default").Create(context.TODO(), TransferPodModelToPod(&podInfo), v1.CreateOptions{})

	require.NoError(t, err)
	require.Equal(t, podInfo.MetaData.Name, create.Name)

	// 测试完毕之后及得删除这个pod
	err = cs.CoreV1().Pods("default").Delete(context.TODO(), podInfo.MetaData.Name, v1.DeleteOptions{})
	require.NoError(t, err)

}
