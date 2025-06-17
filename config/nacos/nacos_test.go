package nacos

import (
	"fmt"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestClient(t *testing.T) {
	client, err := NewNacosClient()
	require.NoError(t, err)
	config, err := client.GetConfig(vo.ConfigParam{
		DataId: "flare-application",
		Group:  "DEFAULT_GROUP",
	})

	require.NoError(t, err)
	fmt.Println(len(config))

}
