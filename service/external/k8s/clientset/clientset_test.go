package clientset

import (
	"github.com/stretchr/testify/require"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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
