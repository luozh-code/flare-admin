package client

import (
	gconfig "flare-admin/config/viper"
	"flare-admin/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	gpuMetricClient proto.GPUMetricsServiceClient
)

func init() {
	//v := viper.New()
	//
	//v.SetConfigFile("application.yaml")
	//if err := v.ReadInConfig(); err != nil {
	//	panic("Failed to read config file: " + err.Error())
	//}

	//endpoint := v.GetString("grpc.gpu_metric.endpoint")
	var err error
	gpuMetricClient, err = NewGPUMetricGrpcClient(gconfig.BootCfg.GRPC.GPUMetric.Endpoint)
	if err != nil {
		panic("Failed to create gRPC client: " + err.Error())
	}
}

func NewGPUMetricGrpcClient(endpoint string) (proto.GPUMetricsServiceClient, error) {
	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	clt := proto.NewGPUMetricsServiceClient(conn)
	return clt, nil
}

func GetGpuMetricClient() proto.GPUMetricsServiceClient {
	if gpuMetricClient == nil {
		panic("gRPC client is not initialized")
	}
	return gpuMetricClient
}
