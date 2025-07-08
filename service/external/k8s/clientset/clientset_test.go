package clientset

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
	metrics "k8s.io/metrics/pkg/client/clientset/versioned"
	"testing"
)

func TestAdd(t *testing.T) {
	clusterName := "cluster1"
	clusterType := "core"
	_, err := AddClientsetFromFile(clusterType, clusterName, "/Users/zyc/GolandProjects/flare-admin/static/test-data/k8s-cluster-context/cluster1.yaml")
	require.NoError(t, err)
	l, err := clientsetMap[clusterName].CoreV1().Namespaces().List(t.Context(), v1.ListOptions{})
	require.NoError(t, err)
	require.NotEqual(t, 0, len(l.Items))
	_, err = clientsetMap[clusterName].ServerVersion()
	require.NoError(t, err)
}

func TestMetric(t *testing.T) {
	cfg, err := clientcmd.BuildConfigFromFlags("", "/Users/zyc/GolandProjects/flare-admin/static/test-data/k8s-cluster-context/cluster1.yaml")
	require.NoError(t, err)
	//cs, err := kubernetes.NewForConfig(cfg)
	//require.NoError(t, err)
	metricsCs, err := metrics.NewForConfig(cfg)
	require.NoError(t, err)
	ctx := context.TODO()

	nodeMetricsList, err := metricsCs.MetricsV1beta1().NodeMetricses().List(ctx, v1.ListOptions{})
	require.NoError(t, err)
	var totalCPUUsageMillicores int64 = 0
	var totalMemoryUsageBytes int64 = 0
	for _, m := range nodeMetricsList.Items {
		totalCPUUsageMillicores += m.Usage.Cpu().MilliValue()
		totalMemoryUsageBytes += m.Usage.Memory().Value()
		m.Usage.Pods().Value()
	}

	fmt.Printf("当前集群 CPU 使用量: %dm\n", totalCPUUsageMillicores)
	fmt.Printf("当前集群 Memory 使用量: %.2fGi\n", float64(totalMemoryUsageBytes)/(1024*1024*1024))

}
